package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Pengelolaan session WAHA (admin → WhatsApp), mengikuti WahaService katilidev:
// satu session = satu nomor WhatsApp pengirim, dipasangkan lewat scan QR.

// Session: ringkasan satu session di server WAHA.
type Session struct {
	Name   string `json:"name"`
	Status string `json:"status"` // STARTING | SCAN_QR_CODE | WORKING | FAILED | STOPPED
	Engine string `json:"engine,omitempty"`
	Me     *struct {
		ID       string `json:"id"`
		PushName string `json:"pushName"`
	} `json:"me,omitempty"`
}

// ErrNotFound: session belum dibuat di WAHA.
var ErrNotFound = errors.New("session belum ada di WAHA")

// ErrCoreOnlyDefault: WAHA Core (versi gratis) hanya mendukung SATU session bernama "default";
// membuat / menyalakan session lain ditolak WAHA (HTTP 422). Session tambahan butuh WAHA Plus.
var ErrCoreOnlyDefault = errors.New(`WAHA di server ini versi Core: hanya bisa satu session bernama "default" ` +
	`(dipakai bersama). Pilih "default" di daftar lalu klik Pakai, atau pakai WAHA Plus untuk session terpisah`)

// coreOnlyDefault mengenali penolakan WAHA Core ("WAHA Core support only 'default' session…").
func coreOnlyDefault(status int, raw []byte) bool {
	if status != http.StatusUnprocessableEntity && status != http.StatusBadRequest {
		return false
	}
	m := strings.ToLower(string(raw))
	return strings.Contains(m, "only 'default'") || strings.Contains(m, "plus version")
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.apiKey != "" {
		req.Header.Set("X-Api-Key", c.apiKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return errors.New("WAHA tidak dapat dijangkau")
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if coreOnlyDefault(resp.StatusCode, raw) {
		return ErrCoreOnlyDefault
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("WAHA HTTP %d%s", resp.StatusCode, errorDetail(raw))
	}
	if out != nil && len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return errors.New("balasan WAHA tidak dikenali")
		}
	}
	return nil
}

func esc(name string) string { return url.PathEscape(name) }

// Sessions: semua session di server WAHA (termasuk yang berhenti).
func (c *Client) Sessions(ctx context.Context) ([]Session, error) {
	var out []Session
	if err := c.do(ctx, http.MethodGet, "/api/sessions?all=true", nil, &out); err != nil {
		return nil, err
	}
	list := out[:0]
	for _, s := range out {
		if s.Name != "" {
			list = append(list, s)
		}
	}
	return list, nil
}

// SessionInfo: status satu session. ErrNotFound bila belum dibuat.
func (c *Client) SessionInfo(ctx context.Context, name string) (Session, error) {
	var s Session
	err := c.do(ctx, http.MethodGet, "/api/sessions/"+esc(name), nil, &s)
	if s.Name == "" {
		s.Name = name
	}
	return s, err
}

// QR: kode QR untuk memasangkan nomor (data URI PNG), "" bila belum tersedia.
func (c *Client) QR(ctx context.Context, name string) (string, error) {
	var out struct {
		Mimetype string `json:"mimetype"`
		Data     string `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/"+esc(name)+"/auth/qr?format=image", nil, &out); err != nil {
		return "", err
	}
	if out.Data == "" {
		return "", nil
	}
	if out.Mimetype == "" {
		out.Mimetype = "image/png"
	}
	return "data:" + out.Mimetype + ";base64," + out.Data, nil
}

// StartSession menyalakan session; belum ada → dibuat sekaligus dinyalakan.
func (c *Client) StartSession(ctx context.Context, name string) error {
	err := c.do(ctx, http.MethodPost, "/api/sessions/"+esc(name)+"/start", nil, nil)
	if errors.Is(err, ErrNotFound) {
		err = c.do(ctx, http.MethodPost, "/api/sessions", map[string]any{"name": name, "start": true}, nil)
	}
	return err
}

// SessionAction: stop | restart | logout (logout = putus pairing, perlu scan QR ulang).
func (c *Client) SessionAction(ctx context.Context, name, action string) error {
	switch action {
	case "stop", "restart", "logout":
	default:
		return errors.New("aksi session tidak dikenal")
	}
	return c.do(ctx, http.MethodPost, "/api/sessions/"+esc(name)+"/"+action, nil, nil)
}

// DeleteSession menghapus session dari WAHA (sekaligus memutus pairing-nya).
func (c *Client) DeleteSession(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodDelete, "/api/sessions/"+esc(name), nil, nil)
}
