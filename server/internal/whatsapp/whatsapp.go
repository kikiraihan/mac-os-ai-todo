// Package whatsapp mengirim notifikasi teks ke WhatsApp lewat WAHA (WhatsApp HTTP API,
// https://waha.devlike.pro) — engine yang sama dengan katilidev. Di VPS, AI Todo memakai
// container WAHA milik katilidev (katilidev-waha) lewat jaringan Docker-nya; lihat DEPLOY.md.
//
// Konfigurasi hanya dari environment (WAHA_BASE_URL, WAHA_API_KEY, WAHA_SESSION), sama
// seperti API key AI: tidak disimpan di database, tidak dikirim ke klien, tidak ditulis ke log.
package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// MaxNumbers: batas nomor tujuan per pengguna.
const MaxNumbers = 5

// MaxGroups: batas grup tujuan per pengguna; MaxAllowedGroups: batas grup yang dibuka admin.
const (
	MaxGroups        = 3
	MaxAllowedGroups = 50
)

// Client: klien WAHA. nil = fitur WhatsApp mati.
type Client struct {
	base   string
	apiKey string
	http   *http.Client
	// EnvUsers: username dari WAHA_USERS (nil = semua pengguna). Admin bisa menggantinya (SetUsers).
	EnvUsers map[string]bool
	// EnvSession: session dari WAHA_SESSION (bawaan). Admin bisa menggantinya (SetSession).
	EnvSession string
	// OnSent dipanggil setiap selesai mencoba mengirim satu pesan (admin → WhatsApp → Log pesan).
	OnSent func(Result)

	mu      sync.RWMutex
	session string
	users   map[string]bool   // yang berlaku sekarang; nil = semua pengguna
	groups  map[string]string // grup yang boleh dipilih pengguna (id → nama), diatur admin; kosong = fitur grup mati
	queue   chan job
}

// Result: hasil satu percobaan kirim — tanpa isi pesan (hanya panjangnya).
type Result struct {
	UserID  int64
	Kind    string // morning | evening | reminder | test | admin
	To      string // nomor lengkap / ID grup; pencatat menyamarkannya (Mask)
	Session string
	Chars   int
	Latency time.Duration
	Err     error
}

type job struct {
	userID int64
	kind   string
	to     []string
	text   string
}

// New membuat klien dari konfigurasi env. baseURL kosong → (nil, nil): fitur mati.
func New(baseURL, apiKey, session, users string) (*Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, nil
	}
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return nil, errors.New("WAHA_BASE_URL harus http(s)://host[:port], mis. http://katilidev-waha:3000")
	}
	if strings.TrimSpace(session) == "" {
		session = "default"
	}
	c := &Client{base: baseURL, apiKey: strings.TrimSpace(apiKey), session: strings.TrimSpace(session), EnvSession: strings.TrimSpace(session),
		http: &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return errors.New("redirect tidak diikuti")
		}},
		queue: make(chan job, 256),
	}
	if names := SplitUsers(users); len(names) > 0 {
		c.EnvUsers = map[string]bool{}
		for _, n := range names {
			c.EnvUsers[n] = true
		}
	}
	c.users = c.EnvUsers
	return c, nil
}

// BaseURL: alamat WAHA (dari WAHA_BASE_URL; bukan rahasia, ditampilkan di admin).
func (c *Client) BaseURL() string { return c.base }

// HasKey: WAHA_API_KEY terisi (nilainya tidak pernah ditampilkan).
func (c *Client) HasKey() bool { return c.apiKey != "" }

// Session: session WAHA yang dipakai mengirim sekarang.
func (c *Client) Session() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session
}

// SetSession mengganti session pengirim (admin → WhatsApp). "" = kembali ke WAHA_SESSION.
func (c *Client) SetSession(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if name = strings.TrimSpace(name); name == "" {
		name = c.EnvSession
	}
	c.session = name
}

var sessionName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// ValidSession: nama session aman dipakai di URL WAHA (huruf, angka, _ dan -).
func ValidSession(name string) bool { return sessionName.MatchString(name) }

// SplitUsers: "Budi, ani" → ["budi", "ani"] (huruf kecil, tanpa kosong & duplikat).
func SplitUsers(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, n := range strings.Split(s, ",") {
		if n = strings.ToLower(strings.TrimSpace(n)); n != "" && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// Allowed: pengguna ini boleh memakai notifikasi WhatsApp.
func (c *Client) Allowed(username string) bool {
	if c == nil {
		return false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.users == nil || c.users[strings.ToLower(username)]
}

// Users: akses yang berlaku sekarang — all = semua pengguna, selain itu daftar username (urut abjad).
func (c *Client) Users() (all bool, names []string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.users == nil {
		return true, []string{}
	}
	names = []string{}
	for n := range c.users {
		names = append(names, n)
	}
	slices.Sort(names)
	return false, names
}

// SetUsers mengganti siapa yang boleh memakai WhatsApp (admin → WhatsApp → Akses pengguna), tanpa restart.
// all = semua pengguna; selain itu hanya names (boleh kosong = tidak ada yang boleh).
func (c *Client) SetUsers(all bool, names []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if all {
		c.users = nil
		return
	}
	c.users = map[string]bool{}
	for _, n := range names {
		if n = strings.ToLower(strings.TrimSpace(n)); n != "" {
			c.users[n] = true
		}
	}
}

// ResetUsers: kembali ke WAHA_USERS dari environment.
func (c *Client) ResetUsers() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.users = c.EnvUsers
}

// SetGroups mengganti grup yang boleh dipilih pengguna sebagai tujuan (admin → WhatsApp → Grup). Kosong = fitur grup mati.
func (c *Client) SetGroups(list []Group) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.groups = map[string]string{}
	for _, g := range list {
		if ValidGroupID(g.ID) {
			c.groups[g.ID] = g.Name
		}
	}
}

// Groups: grup yang dibuka admin, urut nama (lalu ID).
func (c *Client) Groups() []Group {
	out := []Group{}
	if c == nil {
		return out
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	for id, name := range c.groups {
		out = append(out, Group{ID: id, Name: name})
	}
	slices.SortFunc(out, func(a, b Group) int {
		if n := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out
}

// GroupAllowed: grup ini dibuka admin sebagai tujuan.
func (c *Client) GroupAllowed(id string) bool {
	if c == nil {
		return false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.groups[id]
	return ok
}

// Run mengirim antrean pesan satu per satu (dipanggil sekali sebagai goroutine) supaya penjadwal
// tidak menunggu WAHA. Berhenti saat ctx selesai.
func (c *Client) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-c.queue:
			for _, to := range j.to {
				sctx, cancel := context.WithTimeout(ctx, 25*time.Second)
				if err := c.Send(sctx, j.userID, j.kind, to, j.text); err != nil {
					log.Printf("whatsapp: kirim ke %s gagal: %v", Mask(to), err)
				}
				cancel()
			}
		}
	}
}

// Queue menaruh pesan di antrean kirim (tidak menunggu). Antrean penuh → pesan dibuang (dicatat).
// userID & kind hanya untuk log pesan.
func (c *Client) Queue(userID int64, kind string, to []string, text string) {
	if c == nil || len(to) == 0 || strings.TrimSpace(text) == "" {
		return
	}
	select {
	case c.queue <- job{userID: userID, kind: kind, to: append([]string(nil), to...), text: text}:
	default:
		log.Printf("whatsapp: antrean penuh, pesan dibuang")
		for _, to := range to {
			c.record(Result{UserID: userID, Kind: kind, To: to, Session: c.Session(), Chars: len([]rune(text)),
				Err: errors.New("antrean penuh, pesan dibuang")})
		}
	}
}

// Send mengirim satu pesan lalu mencatat hasilnya (OnSent).
func (c *Client) Send(ctx context.Context, userID int64, kind, phone, text string) error {
	session := c.Session()
	start := time.Now()
	err := c.sendText(ctx, session, phone, text)
	c.record(Result{UserID: userID, Kind: kind, To: phone, Session: session, Chars: len([]rune(text)), Latency: time.Since(start), Err: err})
	return err
}

func (c *Client) record(r Result) {
	if c.OnSent != nil {
		c.OnSent(r)
	}
}

// SendText mengirim satu pesan teks ke satu nomor (format internasional tanpa +, mis. 6281234567890) atau
// grup (ID …@g.us) tanpa mencatat.
func (c *Client) SendText(ctx context.Context, phone, text string) error {
	return c.sendText(ctx, c.Session(), phone, text)
}

func (c *Client) sendText(ctx context.Context, session, phone, text string) error {
	body, _ := json.Marshal(map[string]any{"session": session, "chatId": ChatID(phone), "text": text})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/sendText", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.apiKey != "" {
		req.Header.Set("X-Api-Key", c.apiKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return errors.New("WAHA tidak dapat dijangkau")
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode >= 300 {
		return fmt.Errorf("WAHA HTTP %d%s", resp.StatusCode, errorDetail(raw))
	}
	return nil
}

// errorDetail: pesan singkat dari balasan error WAHA (tanpa isi pesan / key).
func errorDetail(raw []byte) string {
	var v struct {
		Message any `json:"message"`
		Error   any `json:"error"`
	}
	if json.Unmarshal(raw, &v) != nil {
		return ""
	}
	for _, m := range []any{v.Message, v.Error} {
		// Validasi NestJS (WAHA) bisa berupa daftar pesan: gabungkan.
		if list, ok := m.([]any); ok {
			var parts []string
			for _, it := range list {
				if s, ok := it.(string); ok && s != "" {
					parts = append(parts, s)
				}
			}
			m = strings.Join(parts, "; ")
		}
		if s, ok := m.(string); ok && s != "" {
			if len(s) > 200 {
				s = s[:200]
			}
			return ": " + s
		}
	}
	return ""
}

// NormalizePhone: "0812-3456-7890" / "+62 812…" / "812…" → "6281234567890". ok=false bila tidak valid.
func NormalizePhone(raw string) (string, bool) {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	p := b.String()
	switch {
	case strings.HasPrefix(p, "0"):
		p = "62" + p[1:]
	case strings.HasPrefix(p, "8"):
		p = "62" + p
	}
	if len(p) < 10 || len(p) > 15 {
		return "", false
	}
	return p, true
}

// ParseNumbers merapikan daftar nomor (buang kosong & duplikat). Error berbahasa Indonesia untuk form.
func ParseNumbers(raw []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, r := range raw {
		if strings.TrimSpace(r) == "" {
			continue
		}
		p, ok := NormalizePhone(r)
		if !ok {
			return nil, fmt.Errorf("nomor WhatsApp tidak valid: %q", strings.TrimSpace(r))
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	if len(out) > MaxNumbers {
		return nil, fmt.Errorf("maksimal %d nomor WhatsApp", MaxNumbers)
	}
	return out, nil
}

// ChatID: tujuan → chatId WAHA. Nomor (6281…) → "6281…@c.us"; ID grup (…@g.us) dipakai apa adanya.
func ChatID(to string) string {
	if ValidGroupID(to) {
		return to
	}
	return to + "@c.us"
}

var groupID = regexp.MustCompile(`^[0-9]{5,40}(-[0-9]{5,20})?@g\.us$`)

// ValidGroupID: ID grup WhatsApp, mis. "120363012345678901@g.us" (lama: "6281234567890-1600000000@g.us").
func ValidGroupID(id string) bool { return groupID.MatchString(id) }

// Mask menyamarkan nomor untuk log: 6281234567890 → 62812•••890; grup → "grup •••901".
func Mask(p string) string {
	if ValidGroupID(p) {
		id := strings.TrimSuffix(p, "@g.us")
		return "grup •••" + id[len(id)-3:]
	}
	if len(p) < 8 {
		return "•••"
	}
	return p[:5] + "•••" + p[len(p)-3:]
}
