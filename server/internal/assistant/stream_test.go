package assistant

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aitodo/server/internal/ai"
	"aitodo/server/internal/db"
)

func TestReplyExtractorChunks(t *testing.T) {
	raw := `<think>"reply": "bukan ini"</think>{"actions":[],"reply":"Halo \"Budi\",\nini é 😀 😀 \\ beres","clarify":null}`
	// potong di setiap posisi dengan ukuran berbeda: hasilnya harus sama
	for _, size := range []int{1, 2, 3, 5, 7, 64} {
		e := newReplyExtractor()
		var out strings.Builder
		for i := 0; i < len(raw); i += size {
			out.WriteString(e.feed(raw[i:min(i+size, len(raw))]))
		}
		if want := "Halo \"Budi\",\nini é 😀 😀 \\ beres"; out.String() != want {
			t.Fatalf("size %d: %q", size, out.String())
		}
	}
	e := newReplyExtractor()
	if got := e.feed(`{"actions":[{"op":"todo.create","title":"x"}]}`); got != "" {
		t.Fatalf("tanpa reply: %q", got)
	}
	if got := newReplyExtractor().feed(`{"clarify": "Jam berapa?"}`); got != "Jam berapa?" {
		t.Fatalf("clarify: %q", got)
	}
}

type recStream struct {
	user   db.ChatMessage
	events []string
}

func (r *recStream) User(m db.ChatMessage) { r.user = m }
func (r *recStream) Delta(t string)        { r.events = append(r.events, "+"+t) }
func (r *recStream) Reset()                { r.events = append(r.events, "reset") }

func TestHandleStream(t *testing.T) {
	// Model pertama gagal (busy) → model kedua menjawab; jawaban akhir sama dengan Handle biasa.
	f := &fakeAI{statuses: []int{503}, replies: []string{`{"reply":"Siap, kucatat.","actions":[{"op":"todo.create","title":"Beli galon"}]}`}}
	a, u := setup(t, f)
	st := &recStream{}
	rep, err := a.HandleStream(context.Background(), u, jkt, "beli galon", 0, st)
	if err != nil {
		t.Fatal(err)
	}
	if st.user.ID == 0 || st.user.Content != "beli galon" {
		t.Fatalf("user %+v", st.user)
	}
	// Reset sebelum tiap panggilan model (sseWriter hanya meneruskannya bila sudah ada teks)
	if strings.Join(st.events, "|") != "reset|reset|+Siap, kucatat." {
		t.Fatalf("events %q", st.events)
	}
	if rep.Assistant.Content != "Siap, kucatat." || rep.Batch == nil {
		t.Fatalf("reply %+v", rep)
	}
	// permintaan ke provider minta stream
	if f.requests[len(f.requests)-1]["stream"] != true {
		t.Fatalf("stream tidak diminta: %v", f.requests[len(f.requests)-1])
	}
}

func TestHandleStreamSSEAndReset(t *testing.T) {
	// Provider stream sungguhan: putaran pertama minta data (todo.list), putaran kedua jawaban akhir.
	rounds := []string{
		`{"reply":"Sebentar, kucek dulu.","actions":[{"op":"todo.list","status":"open"}]}`,
		`{"reply":"Tidak ada todo terbuka.","actions":[]}`,
	}
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		content := rounds[min(n, len(rounds)-1)]
		n++
		w.Header().Set("Content-Type", "text/event-stream")
		for i := 0; i < len(content); i += 4 {
			b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{"content": content[i:min(i+4, len(content))]}}}})
			w.Write([]byte("data: " + string(b) + "\n\n"))
		}
		w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer srv.Close()
	a, u := setup(t, &fakeAI{})
	a.AI = aiForTest(srv.URL)
	st := &recStream{}
	rep, err := a.HandleStream(context.Background(), u, jkt, "todo apa saja?", 0, st)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.ReplaceAll(strings.Join(st.events, ""), "+", "")
	if joined != "resetSebentar, kucek dulu.resetTidak ada todo terbuka." {
		t.Fatalf("events %q", st.events)
	}
	if rep.Assistant.Content != "Tidak ada todo terbuka." {
		t.Fatalf("reply %q", rep.Assistant.Content)
	}
}

func aiForTest(url string) *ai.Registry { return ai.NewRegistryForTest(url) }
