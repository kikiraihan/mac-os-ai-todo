package assistant

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"

	"aitodo/server/internal/db"
)

// Stream menerima kemajuan jawaban asisten selagi model masih menulis (POST /api/chat/stream).
// Semua dipanggil dari goroutine yang sama dengan HandleStream.
type Stream interface {
	// User: pesan pengguna sudah tersimpan (klien bisa mengganti pesan sementaranya).
	User(msg db.ChatMessage)
	// Delta: potongan teks jawaban (isi "reply" dari JSON model), ditambahkan ke yang sudah tampil.
	Delta(text string)
	// Reset: teks yang sudah dikirim dibuang (model berikutnya / putaran kedua menulis ulang jawaban).
	Reset()
}

// replyKey: kunci teks jawaban di JSON rencana model ({"reply": "...", "actions": [...]}).
var replyKey = regexp.MustCompile(`"(?:reply|clarify)"\s*:\s*"`)

// replyExtractor membaca nilai "reply" dari JSON yang masih setengah jadi, potongan demi potongan,
// supaya pengguna melihat jawaban kata per kata tanpa menunggu JSON lengkap. Escape JSON (\n, \", \uXXXX)
// diterjemahkan; escape yang terpotong di ujung potongan ditunggu sampai lengkap.
type replyExtractor struct {
	raw   strings.Builder
	pos   int // posisi baca di dalam string nilai reply; -1 = belum ketemu
	ended bool
}

func newReplyExtractor() *replyExtractor { return &replyExtractor{pos: -1} }

// feed menambahkan potongan balasan model dan mengembalikan teks jawaban baru (bisa "").
func (e *replyExtractor) feed(chunk string) string {
	if e.ended {
		return ""
	}
	e.raw.WriteString(chunk)
	s := e.raw.String()
	if e.pos < 0 {
		base := 0
		// abaikan isi <think>…</think> (model reasoning)
		if i := strings.LastIndex(s, "<think>"); i >= 0 {
			j := strings.LastIndex(s, "</think>")
			if j < i {
				return ""
			}
			base = j + len("</think>")
		}
		loc := replyKey.FindStringIndex(s[base:])
		if loc == nil {
			return ""
		}
		e.pos = base + loc[1]
	}
	var out strings.Builder
	for e.pos < len(s) {
		c := s[e.pos]
		if c == '"' {
			e.ended = true
			break
		}
		if c != '\\' {
			out.WriteByte(c)
			e.pos++
			continue
		}
		if e.pos+1 >= len(s) {
			break // escape terpotong: tunggu potongan berikutnya
		}
		switch esc := s[e.pos+1]; esc {
		case 'n':
			out.WriteByte('\n')
		case 't':
			out.WriteByte('\t')
		case 'r':
		case 'b', 'f':
		case 'u':
			r, n, ok := decodeU(s[e.pos:])
			if !ok {
				return out.String() // \uXXXX belum lengkap
			}
			out.WriteRune(r)
			e.pos += n
			continue
		default: // \" \\ \/
			out.WriteByte(esc)
		}
		e.pos += 2
	}
	return out.String()
}

// decodeU membaca \uXXXX (dan pasangan surrogate \uXXXX\uXXXX) di awal s.
func decodeU(s string) (rune, int, bool) {
	hex := func(h string) (rune, bool) {
		v, err := strconv.ParseUint(h, 16, 16)
		return rune(v), err == nil
	}
	if len(s) < 6 {
		return 0, 0, false
	}
	r, ok := hex(s[2:6])
	if !ok {
		return '�', 6, true
	}
	if utf16.IsSurrogate(r) {
		if len(s) < 12 {
			return 0, 0, false
		}
		if s[6] == '\\' && s[7] == 'u' {
			if r2, ok := hex(s[8:12]); ok {
				return utf16.DecodeRune(r, r2), 12, true
			}
		}
		return '�', 6, true
	}
	return r, 6, true
}
