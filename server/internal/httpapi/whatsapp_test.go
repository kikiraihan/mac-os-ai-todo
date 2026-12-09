package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestAdminWhatsApp(t *testing.T) {
	s, h := newTestServer(t)
	mkAdmin(t, s, "root")
	a := adminLogin(t, h, "root")
	mkUser(t, s, "budi")
	u := login(t, h, "budi")

	// Tanpa WAHA: halaman bilang belum diatur, aksi 501.
	if code, out := a.do("GET", "/api/admin/whatsapp", nil, true); code != 200 || out["configured"] != false {
		t.Fatalf("%d %v", code, out)
	}
	if code, _ := a.do("POST", "/api/admin/whatsapp/test", map[string]string{"number": "0812345678901"}, true); code != 501 {
		t.Fatalf("tes tanpa WAHA: %d", code)
	}
	// Bukan admin → ditolak.
	if code, _ := u.do("GET", "/api/admin/whatsapp", nil, true); code != 401 {
		t.Fatalf("pengguna biasa: %d", code)
	}

	var sent []map[string]any
	waha := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/server/version":
			io.WriteString(w, `{"version":"2026.9.1","engine":"WEBJS","tier":"CORE"}`)
		case r.URL.Path == "/api/sessions" && r.Method == http.MethodGet:
			io.WriteString(w, `[{"name":"default","status":"WORKING","me":{"id":"628111@c.us","pushName":"Katili"}},{"name":"aitodo","status":"SCAN_QR_CODE"}]`)
		case r.URL.Path == "/api/sessions/aitodo":
			io.WriteString(w, `{"name":"aitodo","status":"SCAN_QR_CODE"}`)
		case r.URL.Path == "/api/aitodo/auth/qr":
			io.WriteString(w, `{"mimetype":"image/png","data":"iVBOR"}`)
		case r.URL.Path == "/api/sessions/aitodo/start":
			w.WriteHeader(http.StatusNotFound)
		case r.URL.Path == "/api/sessions/kedua/start": // WAHA Core: hanya session "default"
			w.WriteHeader(http.StatusUnprocessableEntity)
			io.WriteString(w, `{"statusCode":422,"message":"WAHA Core support only 'default' session. You tried to use 'kedua' session. If you want to run more then one WhatsApp account - please get WAHA PLUS version."}`)
		case r.URL.Path == "/api/sessions" && r.Method == http.MethodPost:
			io.WriteString(w, `{}`)
		case r.URL.Path == "/api/sendText":
			var b map[string]any
			json.NewDecoder(r.Body).Decode(&b)
			sent = append(sent, b)
			io.WriteString(w, `{"id":"x"}`)
		case r.Method == http.MethodPost || r.Method == http.MethodDelete:
			io.WriteString(w, `{}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer waha.Close()
	s.WA, _ = whatsapp.New(waha.URL, "k", "default", "")
	s.WA.OnSent = s.RecordWhatsApp

	_, out := a.do("GET", "/api/admin/whatsapp", nil, true)
	if out["configured"] != true || out["session"] != "default" || out["hasKey"] != true || len(out["sessions"].([]any)) != 2 {
		t.Fatalf("ringkasan: %v", out)
	}
	if v, _ := out["wahaVersion"].(map[string]any); v["version"] != "2026.9.1" || v["tier"] != "CORE" {
		t.Fatalf("versi WAHA: %v", out["wahaVersion"])
	}
	if _, has := out["apiKey"]; has {
		t.Fatal("API key tidak boleh dikirim ke klien")
	}

	// Buat session milik AI Todo (belum ada di WAHA → dibuat & dinyalakan), lihat QR-nya.
	if code, out := a.do("POST", "/api/admin/whatsapp/sessions", map[string]string{"name": "../x"}, true); code != 400 {
		t.Fatalf("nama session: %d %v", code, out)
	}
	if code, _ := a.do("POST", "/api/admin/whatsapp/sessions", map[string]string{"name": "aitodo"}, true); code != 409 {
		t.Fatalf("session yang sudah ada: %d", code) // "aitodo" sudah ada di WAHA tiruan
	}
	// WAHA Core menolak session selain "default" → 422 dengan penjelasan (bukan 502), tidak dicatat sebagai milik AI Todo.
	if code, out := a.do("POST", "/api/admin/whatsapp/sessions", map[string]string{"name": "kedua"}, true); code != 422 ||
		!strings.Contains(fmt.Sprint(out["error"]), "2026.6.1") {
		t.Fatalf("WAHA Core: %d %v", code, out)
	}
	if v, _ := s.DB.GetSetting(settingWAOwned); v != "" {
		t.Fatalf("session gagal tidak boleh tercatat: %q", v)
	}
	s.DB.SetSetting(settingWAOwned, "aitodo") // anggap dibuat dari sini
	if code, out := a.do("GET", "/api/admin/whatsapp/sessions/aitodo", nil, true); code != 200 || out["qr"] != "data:image/png;base64,iVBOR" {
		t.Fatalf("QR: %d %v", code, out)
	}
	// Session katilidev hanya bisa dilihat & dipilih, tidak bisa dihentikan / logout / dihapus.
	if code, _ := a.do("POST", "/api/admin/whatsapp/sessions/default/logout", nil, true); code != 403 {
		t.Fatalf("logout session katilidev: %d", code)
	}
	if code, _ := a.do("DELETE", "/api/admin/whatsapp/sessions/default", nil, true); code != 403 {
		t.Fatalf("hapus session katilidev: %d", code)
	}
	if code, _ := a.do("POST", "/api/admin/whatsapp/sessions/aitodo/restart", nil, true); code != 200 {
		t.Fatalf("restart session milik sendiri: %d", code)
	}

	// Pilih session pengirim → dipakai kirim & tersimpan.
	if code, out := a.do("PUT", "/api/admin/whatsapp/session", map[string]string{"session": "aitodo"}, true); code != 200 || out["session"] != "aitodo" {
		t.Fatalf("pilih session: %d %v", code, out)
	}
	if v, _ := s.DB.GetSetting(settingWAOwned); v != "aitodo" {
		t.Fatal(v)
	}
	if code, _ := a.do("DELETE", "/api/admin/whatsapp/sessions/aitodo", nil, true); code != 409 {
		t.Fatalf("hapus session yang sedang dipakai: %d", code)
	}
	if code, out := a.do("POST", "/api/admin/whatsapp/test", map[string]string{"number": "0812-3456-7890", "text": "halo admin"}, true); code != 200 ||
		out["to"] != "62812•••890" {
		t.Fatalf("tes admin: %d %v", code, out)
	}
	if len(sent) != 1 || sent[0]["session"] != "aitodo" || sent[0]["chatId"] != "6281234567890@c.us" {
		t.Fatalf("terkirim: %v", sent)
	}

	// Tes dari pengguna ikut tercatat; log tanpa isi pesan & nomor tersamar.
	u.do("PUT", "/api/me/prefs", map[string]any{"waNumbers": []string{"0857-1111-2222"}}, true)
	if code, _ := u.do("POST", "/api/whatsapp/test", nil, true); code != 200 {
		t.Fatalf("tes pengguna: %d", code)
	}
	code, out := a.do("GET", "/api/admin/whatsapp/messages", nil, true)
	items := out["items"].([]any)
	if code != 200 || len(items) != 2 || out["total"] != float64(2) {
		t.Fatalf("log: %d %v", code, out)
	}
	first := items[0].(map[string]any)
	if first["kind"] != "test" || first["username"] != "budi" || first["recipient"] != "62857•••222" || first["ok"] != true {
		t.Fatalf("baris log: %v", first)
	}
	for _, it := range items {
		raw, _ := json.Marshal(it)
		if strings.Contains(string(raw), "halo admin") || strings.Contains(string(raw), "6281234567890") {
			t.Fatalf("log tidak boleh berisi isi pesan / nomor lengkap: %s", raw)
		}
	}
	if _, out := a.do("GET", "/api/admin/whatsapp/messages?kind=admin", nil, true); out["total"] != float64(1) {
		t.Fatalf("filter jenis: %v", out)
	}
	if _, out := a.do("GET", "/api/admin/whatsapp", nil, true); out["sent7d"] != float64(2) {
		t.Fatalf("statistik: %v", out)
	}
	if code, out := a.do("POST", "/api/admin/whatsapp/messages/delete", map[string]any{"all": true}, true); code != 200 || out["deleted"] != float64(2) {
		t.Fatalf("kosongkan log: %d %v", code, out)
	}
}

func TestAdminWhatsAppAccess(t *testing.T) {
	s, h := newTestServer(t)
	mkAdmin(t, s, "root")
	a := adminLogin(t, h, "root")
	mkUser(t, s, "budi")
	mkUser(t, s, "ani")
	budi := login(t, h, "budi")
	ani := login(t, h, "ani")
	waha := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/sessions" {
			io.WriteString(w, `[]`)
			return
		}
		io.WriteString(w, `{}`)
	}))
	defer waha.Close()
	s.WA, _ = whatsapp.New(waha.URL, "", "", "budi") // WAHA_USERS=budi

	enabled := func(c *client) bool {
		_, me := c.do("GET", "/api/me", nil, true)
		return me["whatsapp"].(map[string]any)["enabled"] == true
	}
	_, out := a.do("GET", "/api/admin/whatsapp", nil, true)
	acc := out["access"].(map[string]any)
	if acc["source"] != "env" || acc["all"] != false || len(acc["users"].([]any)) != 1 || len(out["accounts"].([]any)) != 2 {
		t.Fatalf("awal (dari .env): %v / %v", acc, out["accounts"])
	}
	if !enabled(budi) || enabled(ani) {
		t.Fatal("WAHA_USERS=budi")
	}

	// Pilih pengguna dari admin → langsung berlaku, tanpa restart.
	if code, out := a.do("PUT", "/api/admin/whatsapp/access", map[string]any{"mode": "list", "users": []string{"Ani"}}, true); code != 200 ||
		out["access"].(map[string]any)["source"] != "admin" {
		t.Fatalf("pilih: %d %v", code, out)
	}
	if enabled(budi) || !enabled(ani) {
		t.Fatal("akses baru belum berlaku")
	}
	if code, _ := budi.do("PUT", "/api/me/prefs", map[string]any{"waNumbers": []string{"081234567890"}}, true); code != 400 {
		t.Fatalf("pengguna yang dicabut tidak boleh menyimpan nomor: %d", code)
	}
	if code, _ := a.do("PUT", "/api/admin/whatsapp/access", map[string]any{"mode": "list", "users": []string{"hantu"}}, true); code != 400 {
		t.Fatalf("username tidak ada: %d", code)
	}
	if code, _ := a.do("PUT", "/api/admin/whatsapp/access", map[string]any{"mode": "semua"}, true); code != 400 {
		t.Fatalf("mode tidak dikenal: %d", code)
	}
	// Bertahan setelah server mulai ulang.
	s.WA, _ = whatsapp.New(waha.URL, "", "", "budi")
	s.LoadWhatsAppSession()
	if enabled(budi) || !enabled(ani) {
		t.Fatal("akses dari admin hilang setelah restart")
	}

	// Semua pengguna, lalu daftar kosong (tidak ada yang boleh), lalu kembali ke .env.
	a.do("PUT", "/api/admin/whatsapp/access", map[string]any{"mode": "all"}, true)
	if !enabled(budi) || !enabled(ani) {
		t.Fatal("semua pengguna")
	}
	a.do("PUT", "/api/admin/whatsapp/access", map[string]any{"mode": "list", "users": []string{}}, true)
	if enabled(budi) || enabled(ani) {
		t.Fatal("daftar kosong = tidak ada yang boleh")
	}
	_, out = a.do("PUT", "/api/admin/whatsapp/access", map[string]any{"mode": "env"}, true)
	if out["access"].(map[string]any)["source"] != "env" || !enabled(budi) || enabled(ani) {
		t.Fatalf("kembali ke .env: %v", out)
	}
	// Bukan admin → ditolak.
	if code, _ := budi.do("PUT", "/api/admin/whatsapp/access", map[string]any{"mode": "all"}, true); code != 401 {
		t.Fatalf("pengguna biasa: %d", code)
	}
}

func TestWhatsAppGroups(t *testing.T) {
	s, h := newTestServer(t)
	mkAdmin(t, s, "root")
	a := adminLogin(t, h, "root")
	mkUser(t, s, "budi")
	mkUser(t, s, "ani")
	budi := login(t, h, "budi")
	ani := login(t, h, "ani")
	const kantor = "120363000000000001@g.us"
	var sent []map[string]any
	joined := 0
	waha := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/default/groups/join-info":
			if r.URL.Query().Get("code") != "KantorKode123" {
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, `{"message":"bad-request"}`)
				return
			}
			io.WriteString(w, `{"id":"`+kantor+`","subject":"Tim Kantor"}`)
		case "/api/default/groups":
			io.WriteString(w, `[]`)
		case "/api/default/groups/join":
			joined++
			io.WriteString(w, `{"id":"`+kantor+`"}`)
		case "/api/sendText":
			var b map[string]any
			json.NewDecoder(r.Body).Decode(&b)
			sent = append(sent, b)
			io.WriteString(w, `{"id":"x"}`)
		default:
			io.WriteString(w, `[]`)
		}
	}))
	defer waha.Close()
	s.WA, _ = whatsapp.New(waha.URL, "k", "default", "")
	s.WA.OnSent = s.RecordWhatsApp

	_, me := budi.do("GET", "/api/me", nil, true)
	if me["whatsapp"].(map[string]any)["groups"] != true {
		t.Fatalf("bawaan: grup nyala: %v", me["whatsapp"])
	}
	// Bukan tautan undangan / tautan tidak berlaku → ditolak, tidak bergabung.
	if code, _ := budi.do("POST", "/api/whatsapp/groups", map[string]string{"link": "https://evil.com/KantorKode123"}, true); code != 400 {
		t.Fatalf("bukan tautan undangan: %d", code)
	}
	if code, out := budi.do("POST", "/api/whatsapp/groups", map[string]string{"link": "https://chat.whatsapp.com/SalahKode123"}, true); code != 400 ||
		!strings.Contains(fmt.Sprint(out["error"]), "tidak berlaku") || joined != 0 {
		t.Fatalf("tautan salah: %d %v", code, out)
	}
	// ID grup tidak bisa ditambahkan langsung lewat prefs.
	if code, _ := budi.do("PUT", "/api/me/prefs", map[string]any{"waGroups": []string{kantor}}, true); code != 400 {
		t.Fatalf("ID grup langsung: %d", code)
	}

	// Tempel tautan → nomor pengirim bergabung, grup jadi tujuan; isi di grup bawaannya disembunyikan.
	code, out := budi.do("POST", "/api/whatsapp/groups", map[string]string{"link": " https://chat.whatsapp.com/KantorKode123?mode=r "}, true)
	if code != 200 || joined != 1 || out["group"].(map[string]any)["name"] != "Tim Kantor" {
		t.Fatalf("tambah grup: %d %v", code, out)
	}
	p := out["prefs"].(map[string]any)
	if g := p["waGroups"].([]any); len(g) != 1 || g[0].(map[string]any)["id"] != kantor || p["waGroupContent"] != false {
		t.Fatalf("prefs: %v", p)
	}
	// Tautan yang sama lagi = tidak dobel.
	if _, out := budi.do("POST", "/api/whatsapp/groups", map[string]string{"link": "https://chat.whatsapp.com/KantorKode123"}, true); out["added"] != false ||
		len(out["prefs"].(map[string]any)["waGroups"].([]any)) != 1 {
		t.Fatalf("tambah dua kali: %v", out)
	}
	// Grup milik budi bukan milik ani.
	if code, _ := ani.do("PUT", "/api/me/prefs", map[string]any{"waGroups": []string{kantor}}, true); code != 400 {
		t.Fatalf("grup pengguna lain: %d", code)
	}

	// Tes hanya ke grup (tanpa nomor), tercatat dengan ID tersamar.
	if code, out := budi.do("POST", "/api/whatsapp/test", nil, true); code != 200 || out["sent"] != float64(1) ||
		len(sent) != 1 || sent[0]["chatId"] != kantor {
		t.Fatalf("tes grup: %d %v %v", code, out, sent)
	}
	_, out = a.do("GET", "/api/admin/whatsapp/messages", nil, true)
	if rec := out["items"].([]any)[0].(map[string]any)["recipient"]; rec != "grup •••001" {
		t.Fatalf("log grup: %v", rec)
	}

	// Admin mematikan grup: tidak bisa menambah, tes tanpa tujuan, /me bilang mati; bertahan setelah restart.
	if code, _ := budi.do("PUT", "/api/admin/whatsapp/groups", map[string]any{"enabled": false}, true); code != 401 {
		t.Fatalf("pengguna biasa: %d", code)
	}
	if code, out := a.do("PUT", "/api/admin/whatsapp/groups", map[string]any{"enabled": false}, true); code != 200 || out["groupsEnabled"] != false {
		t.Fatalf("matikan grup: %d %v", code, out)
	}
	s.WA, _ = whatsapp.New(waha.URL, "k", "default", "")
	s.LoadWhatsAppSession()
	if code, _ := budi.do("POST", "/api/whatsapp/groups", map[string]string{"link": "https://chat.whatsapp.com/KantorKode123"}, true); code != 403 {
		t.Fatalf("grup dimatikan: %d", code)
	}
	if code, _ := budi.do("POST", "/api/whatsapp/test", nil, true); code != 400 {
		t.Fatalf("tes saat grup dimatikan: %d", code)
	}
	if _, me := budi.do("GET", "/api/me", nil, true); me["whatsapp"].(map[string]any)["groups"] != false {
		t.Fatalf("me: %v", me["whatsapp"])
	}
	a.do("PUT", "/api/admin/whatsapp/groups", map[string]any{"enabled": true}, true)

	// Hapus grup lewat prefs (menyisakan daftar kosong).
	if code, out := budi.do("PUT", "/api/me/prefs", map[string]any{"waGroups": []string{}}, true); code != 200 ||
		len(out["prefs"].(map[string]any)["waGroups"].([]any)) != 0 {
		t.Fatalf("hapus grup: %d %v", code, out)
	}
}
