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
	"strings"
	"time"
)

// MaxNumbers: batas nomor tujuan per pengguna.
const MaxNumbers = 5

// Client: klien WAHA. nil = fitur WhatsApp mati.
type Client struct {
	base    string
	apiKey  string
	session string
	http    *http.Client
	// Users: username yang boleh memakai WhatsApp (WAHA_USERS); kosong = semua pengguna.
	Users map[string]bool

	queue chan job
}

type job struct {
	to   []string
	text string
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
	c := &Client{base: baseURL, apiKey: strings.TrimSpace(apiKey), session: strings.TrimSpace(session),
		http: &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return errors.New("redirect tidak diikuti")
		}},
		queue: make(chan job, 256),
	}
	for _, name := range strings.Split(users, ",") {
		if name = strings.ToLower(strings.TrimSpace(name)); name != "" {
			if c.Users == nil {
				c.Users = map[string]bool{}
			}
			c.Users[name] = true
		}
	}
	return c, nil
}

// Allowed: pengguna ini boleh memakai notifikasi WhatsApp.
func (c *Client) Allowed(username string) bool {
	return c != nil && (c.Users == nil || c.Users[strings.ToLower(username)])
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
				if err := c.SendText(sctx, to, j.text); err != nil {
					log.Printf("whatsapp: kirim ke %s gagal: %v", Mask(to), err)
				}
				cancel()
			}
		}
	}
}

// Queue menaruh pesan di antrean kirim (tidak menunggu). Antrean penuh → pesan dibuang (dicatat).
func (c *Client) Queue(to []string, text string) {
	if c == nil || len(to) == 0 || strings.TrimSpace(text) == "" {
		return
	}
	select {
	case c.queue <- job{to: append([]string(nil), to...), text: text}:
	default:
		log.Printf("whatsapp: antrean penuh, pesan dibuang")
	}
}

// SendText mengirim satu pesan teks ke satu nomor (format internasional tanpa +, mis. 6281234567890).
func (c *Client) SendText(ctx context.Context, phone, text string) error {
	body, _ := json.Marshal(map[string]any{"session": c.session, "chatId": phone + "@c.us", "text": text})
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

// Mask menyamarkan nomor untuk log: 6281234567890 → 62812•••890.
func Mask(p string) string {
	if len(p) < 8 {
		return "•••"
	}
	return p[:5] + "•••" + p[len(p)-3:]
}
