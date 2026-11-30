package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"aitodo/server/internal/whatsapp"
)

func TestWhatsAppPrefsAndTest(t *testing.T) {
	s, h := newTestServer(t)
	mkUser(t, s, "budi")
	c := login(t, h, "budi")

	// Server tanpa WAHA: /me bilang mati, nomor ditolak, bawaan tetap terlihat.
	_, me := c.do("GET", "/api/me", nil, true)
	if me["whatsapp"].(map[string]any)["enabled"] != false {
		t.Fatalf("whatsapp: %v", me["whatsapp"])
	}
	p := me["prefs"].(map[string]any)
	if p["waMorningTime"] != "09:00" || p["waEveningTime"] != "21:00" || p["waReminders"] != true || len(p["waNumbers"].([]any)) != 0 {
		t.Fatalf("bawaan: %v", p)
	}
	if code, _ := c.do("PUT", "/api/me/prefs", map[string]any{"waNumbers": []string{"08123456789"}}, true); code != 400 {
		t.Fatalf("WA mati, nomor harus ditolak: %d", code)
	}
	if code, _ := c.do("POST", "/api/whatsapp/test", nil, true); code != http.StatusNotImplemented {
		t.Fatalf("tes WA mati: %d", code)
	}

	var sent atomic.Int32
	waha := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		json.NewDecoder(r.Body).Decode(&b)
		sent.Add(1)
		io.WriteString(w, `{"id":"ok"}`)
	}))
	defer waha.Close()
	s.WA, _ = whatsapp.New(waha.URL, "k", "", "")

	if code, _ := c.do("POST", "/api/whatsapp/test", nil, true); code != 400 {
		t.Fatalf("tes tanpa nomor: %d", code)
	}
	if code, out := c.do("PUT", "/api/me/prefs", map[string]any{"waNumbers": []string{"0812-3456-7890", "abc"}}, true); code != 400 {
		t.Fatalf("nomor tidak valid: %d %v", code, out)
	}
	code, out := c.do("PUT", "/api/me/prefs", map[string]any{"waNumbers": []string{"0812-3456-7890", "+62 857 1111 2222", "081234567890"},
		"waMorningTime": "08:30", "waEveningTime": "", "waReminders": false}, true)
	if code != 200 {
		t.Fatalf("simpan: %d %v", code, out)
	}
	p = out["prefs"].(map[string]any)
	if nums := p["waNumbers"].([]any); len(nums) != 2 || nums[0] != "6281234567890" || p["waMorningTime"] != "08:30" ||
		p["waEveningTime"] != "" || p["waReminders"] != false {
		t.Fatalf("prefs: %v", p)
	}
	if code, _ := c.do("PUT", "/api/me/prefs", map[string]any{"waEveningTime": "25:00"}, true); code != 400 {
		t.Fatalf("jam tidak valid: %d", code)
	}
	if code, out := c.do("POST", "/api/whatsapp/test", nil, true); code != 200 || out["sent"] != float64(2) || sent.Load() != 2 {
		t.Fatalf("tes: %d %v (%d)", code, out, sent.Load())
	}
	// Pengaturan lain tidak menghapus nomor.
	c.do("PUT", "/api/me/prefs", map[string]any{"dueNotify": false}, true)
	_, me = c.do("GET", "/api/me", nil, true)
	if len(me["prefs"].(map[string]any)["waNumbers"].([]any)) != 2 || me["whatsapp"].(map[string]any)["enabled"] != true {
		t.Fatalf("me: %v", me)
	}
	// WAHA_USERS tanpa pengguna ini.
	s.WA, _ = whatsapp.New(waha.URL, "k", "", "ani")
	if code, _ := c.do("POST", "/api/whatsapp/test", nil, true); code != http.StatusNotImplemented {
		t.Fatalf("WAHA_USERS: %d", code)
	}
}
