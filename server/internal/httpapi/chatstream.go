package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"aitodo/server/internal/core"
	"aitodo/server/internal/db"
)

// postChatStream: POST /api/chat/stream — sama dengan POST /api/chat, tetapi jawabannya dikirim sebagai
// Server-Sent Events supaya klien bisa menampilkan teks kata per kata (pola sama dengan tiara-monolith):
//
//	event: user   data: <ChatMessage>        pesan pengguna tersimpan
//	event: delta  data: {"text":"…"}         potongan jawaban, tambahkan ke teks yang sudah tampil
//	event: reset  data: {}                   buang teks yang sudah tampil (model lain / putaran kedua)
//	event: done   data: <Reply>              hasil akhir (sama dengan POST /api/chat) — selalu dipakai
//	event: error  data: {"error":"…"}        gagal setelah stream dimulai
//
// Kesalahan sebelum stream dimulai (validasi, batas pesan, belum masuk) tetap berupa JSON biasa + status HTTP.
func (s *Server) postChatStream(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Message string `json:"message"`
		ModelID int64  `json:"modelId"`
	}
	if !decode(w, r, &in) {
		return
	}
	u := userOf(r)
	if !s.chatQuota(w, u, in.Message) {
		return
	}
	sse := &sseWriter{w: w}
	defer sse.stop()
	rep, err := s.Assistant.HandleStream(r.Context(), u, s.loc(u), in.Message, in.ModelID, sse)
	if err != nil {
		if !sse.started {
			fail(w, err)
			return
		}
		msg := "terjadi kesalahan di server"
		var ve *core.ValidationError
		if errors.As(err, &ve) {
			msg = ve.Msg
		} else {
			log.Printf("api: chat stream: %v", err)
		}
		sse.send("error", map[string]string{"error": msg})
		return
	}
	s.Hub.Bump(u.ID)
	sse.send("done", rep)
}

// sseWriter: penulis Server-Sent Events yang baru mengirim header saat event pertama
// (supaya kesalahan validasi masih bisa dijawab JSON biasa), plus ping berkala.
type sseWriter struct {
	mu      sync.Mutex
	w       http.ResponseWriter
	rc      *http.ResponseController
	started bool
	text    bool // sudah ada delta sejak reset terakhir
	quit    chan struct{}
	closed  bool // handler sudah selesai: jangan menulis lagi ke w
}

func (e *sseWriter) begin() {
	if e.started {
		return
	}
	e.started = true
	h := e.w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-store, no-transform")
	h.Set("X-Accel-Buffering", "no") // nginx: jangan tahan potongan jawaban
	e.rc = http.NewResponseController(e.w)
	// jawaban AI bisa sampai ±75 detik + beberapa model; jangan dipotong WriteTimeout server
	_ = e.rc.SetWriteDeadline(time.Now().Add(5 * time.Minute))
	e.w.WriteHeader(http.StatusOK)
	quit := make(chan struct{})
	e.quit = quit
	go func() {
		t := time.NewTicker(10 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-quit:
				return
			case <-t.C:
				e.mu.Lock()
				if !e.closed {
					_, _ = e.w.Write([]byte(": ping\n\n"))
					_ = e.rc.Flush()
				}
				e.mu.Unlock()
			}
		}
	}()
}

func (e *sseWriter) stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.closed = true
	if e.quit != nil {
		close(e.quit)
		e.quit = nil
	}
}

func (e *sseWriter) send(event string, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.begin()
	// JSON tidak berisi baris baru mentah, jadi satu baris data cukup.
	_, _ = e.w.Write([]byte("event: " + event + "\ndata: " + string(b) + "\n\n"))
	_ = e.rc.Flush()
}

// assistant.Stream

func (e *sseWriter) User(msg db.ChatMessage) { e.send("user", msg) }

func (e *sseWriter) Delta(text string) {
	e.text = true
	e.send("delta", map[string]string{"text": text})
}

func (e *sseWriter) Reset() {
	if !e.text {
		return // belum ada teks yang tampil: tidak perlu memberi tahu klien
	}
	e.text = false
	e.send("reset", struct{}{})
}
