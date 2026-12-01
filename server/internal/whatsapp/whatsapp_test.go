package whatsapp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNormalizeAndParse(t *testing.T) {
	for in, want := range map[string]string{
		"0812-3456-7890":    "6281234567890",
		"+62 812 3456 7890": "6281234567890",
		"81234567890":       "6281234567890",
		"6281234567890":     "6281234567890",
	} {
		if got, ok := NormalizePhone(in); !ok || got != want {
			t.Errorf("%q → %q %v", in, got, ok)
		}
	}
	if _, ok := NormalizePhone("12345"); ok {
		t.Error("nomor pendek harus ditolak")
	}
	nums, err := ParseNumbers([]string{"0812 3456 7890", "", "+6281234567890", "0857-1111-2222"})
	if err != nil || strings.Join(nums, ",") != "6281234567890,6285711112222" {
		t.Fatalf("%v %v", nums, err)
	}
	if _, err := ParseNumbers([]string{"abc"}); err == nil {
		t.Fatal("nomor tidak valid harus ditolak")
	}
	if _, err := ParseNumbers([]string{"0811111111", "0812222222", "0813333333", "0814444444", "0815555555", "0816666666"}); err == nil {
		t.Fatal("lebih dari 5 nomor harus ditolak")
	}
	if Mask("6281234567890") != "62812•••890" {
		t.Fatal(Mask("6281234567890"))
	}
}

func TestNewAndAllowed(t *testing.T) {
	if c, err := New("", "k", "", ""); c != nil || err != nil {
		t.Fatal("tanpa WAHA_BASE_URL = mati")
	}
	if _, err := New("ftp://x", "", "", ""); err == nil {
		t.Fatal("skema selain http(s) ditolak")
	}
	var nilClient *Client
	if nilClient.Allowed("budi") {
		t.Fatal("klien nil tidak mengizinkan siapa pun")
	}
	c, _ := New("http://katilidev-waha:3000/", "", "", "")
	if !c.Allowed("siapa") {
		t.Fatal("WAHA_USERS kosong = semua pengguna")
	}
	c, _ = New("http://katilidev-waha:3000", "", "", " Budi, ani ")
	if !c.Allowed("budi") || !c.Allowed("ANI") || c.Allowed("joko") {
		t.Fatal("WAHA_USERS")
	}
}

func TestSendAndQueue(t *testing.T) {
	got := make(chan map[string]any, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/sendText" || r.Header.Get("X-Api-Key") != "rahasia" {
			w.WriteHeader(http.StatusUnauthorized)
			io.WriteString(w, `{"message":"Unauthorized"}`)
			return
		}
		var b map[string]any
		json.NewDecoder(r.Body).Decode(&b)
		if b["chatId"] == "6280000000000@c.us" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			io.WriteString(w, `{"message":"Session 'default' is not working"}`)
			return
		}
		got <- b
		io.WriteString(w, `{"id":"x"}`)
	}))
	defer srv.Close()
	c, _ := New(srv.URL, "rahasia", "aitodo", "")
	if err := c.SendText(context.Background(), "6281234567890", "halo"); err != nil {
		t.Fatal(err)
	}
	if b := <-got; b["chatId"] != "6281234567890@c.us" || b["session"] != "aitodo" || b["text"] != "halo" {
		t.Fatalf("body %v", b)
	}
	if err := c.SendText(context.Background(), "6280000000000", "x"); err == nil || !strings.Contains(err.Error(), "not working") {
		t.Fatalf("err %v", err)
	}

	results := make(chan Result, 4)
	c.OnSent = func(r Result) { results <- r }
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go c.Run(ctx)
	c.Queue(7, "morning", []string{"6281111111111", "6280000000000"}, "rutin")
	select {
	case b := <-got:
		if b["text"] != "rutin" {
			t.Fatalf("body %v", b)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("antrean tidak terkirim")
	}
	// Setiap percobaan tercatat (berhasil & gagal), tanpa isi pesan — hanya panjangnya.
	for i, wantOK := range []bool{true, false} {
		select {
		case r := <-results:
			if r.UserID != 7 || r.Kind != "morning" || r.Session != "aitodo" || r.Chars != 5 || (r.Err == nil) != wantOK {
				t.Fatalf("hasil %d: %+v", i, r)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("hasil tidak tercatat")
		}
	}
	// Session bisa diganti admin; kosong = kembali ke WAHA_SESSION.
	c.SetSession("kedua")
	if c.Session() != "kedua" {
		t.Fatal(c.Session())
	}
	c.SetSession("")
	if c.Session() != "aitodo" {
		t.Fatal(c.Session())
	}
}

func TestSessions(t *testing.T) {
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.RequestURI())
		switch {
		case r.URL.Path == "/api/sessions" && r.Method == http.MethodGet:
			io.WriteString(w, `[{"name":"default","status":"WORKING","me":{"id":"628111@c.us","pushName":"Katili"}},{"name":"aitodo","status":"SCAN_QR_CODE"},{}]`)
		case r.URL.Path == "/api/sessions/aitodo":
			io.WriteString(w, `{"name":"aitodo","status":"SCAN_QR_CODE"}`)
		case r.URL.Path == "/api/aitodo/auth/qr":
			io.WriteString(w, `{"mimetype":"image/png","data":"iVBOR"}`)
		case r.URL.Path == "/api/sessions/baru/start":
			w.WriteHeader(http.StatusNotFound)
		case r.URL.Path == "/api/sessions" && r.Method == http.MethodPost:
			io.WriteString(w, `{"name":"baru"}`)
		case strings.HasPrefix(r.URL.Path, "/api/sessions/aitodo/"):
			io.WriteString(w, `{}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	c, _ := New(srv.URL, "k", "", "")
	ctx := context.Background()
	list, err := c.Sessions(ctx)
	if err != nil || len(list) != 2 || list[0].Me == nil || list[0].Me.PushName != "Katili" {
		t.Fatalf("%v %+v", err, list)
	}
	if s, err := c.SessionInfo(ctx, "aitodo"); err != nil || s.Status != "SCAN_QR_CODE" {
		t.Fatalf("%v %+v", err, s)
	}
	if _, err := c.SessionInfo(ctx, "tidakada"); err != ErrNotFound {
		t.Fatalf("err %v", err)
	}
	if qr, err := c.QR(ctx, "aitodo"); err != nil || qr != "data:image/png;base64,iVBOR" {
		t.Fatalf("%v %q", err, qr)
	}
	if err := c.StartSession(ctx, "baru"); err != nil {
		t.Fatal(err)
	}
	if err := c.SessionAction(ctx, "aitodo", "logout"); err != nil {
		t.Fatal(err)
	}
	if err := c.SessionAction(ctx, "aitodo", "hapus"); err == nil {
		t.Fatal("aksi tak dikenal harus ditolak")
	}
	want := "POST /api/sessions/baru/start|POST /api/sessions|POST /api/sessions/aitodo/logout"
	if got := strings.Join(calls[4:7], "|"); got != want {
		t.Fatalf("panggilan: %s", got)
	}
	if !ValidSession("ai-todo_2") || ValidSession("../x") || ValidSession("") {
		t.Fatal("ValidSession")
	}
}
