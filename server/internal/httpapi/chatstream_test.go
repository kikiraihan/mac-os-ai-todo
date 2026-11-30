package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChatStreamEndpoint(t *testing.T) {
	s, h := newTestServer(t)
	mkUser(t, s, "budi")
	c := login(t, h, "budi")

	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/chat/stream", strings.NewReader(body))
		req.Header.Set(csrfHeader, "1")
		req.AddCookie(c.cookie)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// Kesalahan validasi sebelum stream dimulai: JSON biasa + status HTTP.
	rec := post(`{"message":"  "}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"error"`) {
		t.Fatalf("kosong: %d %s", rec.Code, rec.Body)
	}

	// Perintah tanpa AI: event user lalu done (berisi jawaban akhir), tipe text/event-stream.
	rec = post(`{"message":"/bantuan"}`)
	body := rec.Body.String()
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("stream: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	iu, id := strings.Index(body, "event: user\ndata: {"), strings.Index(body, "event: done\ndata: {")
	if iu < 0 || id < iu || !strings.Contains(body[id:], `"assistant":{`) {
		t.Fatalf("events: %s", body)
	}

	// Riwayat ikut tersimpan seperti POST /api/chat.
	if code, out := c.do("GET", "/api/chat", nil, true); code != 200 || len(out["messages"].([]any)) != 2 {
		t.Fatalf("riwayat: %d %v", code, out)
	}

	// Tanpa header CSRF tetap ditolak.
	req := httptest.NewRequest("POST", "/api/chat/stream", strings.NewReader(`{"message":"hai"}`))
	req.AddCookie(c.cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("csrf: %d", rec.Code)
	}
}
