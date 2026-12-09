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
	"regexp"
	"slices"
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

// UnmarshalJSON membaca balasan session WAHA dengan longgar: bentuknya beda antarversi / engine
// (mis. GOWS mengirim "engine" sebagai objek {"engine": "GOWS", …} di GET /api/sessions/{name},
// "me.id" bisa objek {"_serialized": …}). Kolom yang bentuknya tidak dikenal dilewati, bukan menggagalkan
// seluruh balasan (dulu → "balasan WAHA tidak dikenali" → HTTP 502 di kartu Scan QR).
func (s *Session) UnmarshalJSON(b []byte) error {
	var raw struct {
		Name   string          `json:"name"`
		Status string          `json:"status"`
		Engine json.RawMessage `json:"engine"`
		Me     json.RawMessage `json:"me"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	*s = Session{Name: raw.Name, Status: raw.Status, Engine: looseString(raw.Engine, "engine")}
	var me struct {
		ID       json.RawMessage `json:"id"`
		PushName json.RawMessage `json:"pushName"`
	}
	if len(raw.Me) > 0 && json.Unmarshal(raw.Me, &me) == nil {
		id := looseString(me.ID, "_serialized")
		if id != "" {
			s.Me = &struct {
				ID       string `json:"id"`
				PushName string `json:"pushName"`
			}{ID: id, PushName: looseString(me.PushName, "")}
		}
	}
	return nil
}

// looseString: nilai JSON berupa teks, atau objek yang menyimpan teks di kolom key; selain itu "".
func looseString(raw json.RawMessage, key string) string {
	var str string
	if len(raw) == 0 || json.Unmarshal(raw, &str) == nil {
		return str
	}
	if key == "" {
		return ""
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil {
		return ""
	}
	_ = json.Unmarshal(obj[key], &str)
	return str
}

// ErrNotFound: session belum dibuat di WAHA.
var ErrNotFound = errors.New("session belum ada di WAHA")

// ErrCoreOnlyDefault: WAHA versi lama (sebelum 2026.6.1, saat banyak session masih fitur berbayar Plus) hanya
// mendukung SATU session bernama "default"; membuat / menyalakan session lain ditolak WAHA (HTTP 422).
// Sejak 2026.6.1 semua fitur Plus termasuk banyak session ada di image gratis.
var ErrCoreOnlyDefault = errors.New(`versi WAHA di server masih lama (sebelum 2026.6.1): hanya bisa satu session bernama "default" ` +
	`(dipakai bersama). Perbarui WAHA untuk memakai banyak session, atau pilih "default" di daftar lalu klik Pakai`)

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

// Group: grup WhatsApp yang diikuti nomor pengirim.
type Group struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SessionGroups: grup yang diikuti nomor pengirim (session aktif), urut nama. Hanya ID & nama yang diambil.
func (c *Client) SessionGroups(ctx context.Context) ([]Group, error) {
	var raw json.RawMessage
	if err := c.do(ctx, http.MethodGet, "/api/"+esc(c.Session())+"/groups", nil, &raw); err != nil {
		return nil, err
	}
	list, err := parseGroups(raw)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(list, func(a, b Group) int {
		if n := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})
	return list, nil
}

// parseGroups membaca balasan GET /api/{session}/groups dari berbagai engine WAHA: daftar objek (WEBJS / NOWEB baru)
// atau objek berkunci ID (NOWEB lama); id berupa teks, {"_serialized": …} atau "JID" (GOWS); nama di "subject" atau "name".
func parseGroups(raw []byte) ([]Group, error) {
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		var byID map[string]json.RawMessage
		if json.Unmarshal(raw, &byID) != nil {
			return nil, errors.New("balasan WAHA tidak dikenali")
		}
		for _, v := range byID {
			items = append(items, v)
		}
	}
	out := []Group{}
	seen := map[string]bool{}
	for _, it := range items {
		var g struct {
			ID      json.RawMessage `json:"id"`
			JID     string          `json:"JID"` // GOWS (whatsmeow): {"JID": "…@g.us", "Name": "…"}
			Subject string          `json:"subject"`
			Name    string          `json:"name"`
		}
		if json.Unmarshal(it, &g) != nil {
			continue
		}
		if len(g.ID) == 0 && g.JID != "" {
			g.ID, _ = json.Marshal(g.JID)
		}
		var id string
		if json.Unmarshal(g.ID, &id) != nil {
			var obj struct {
				Serialized string `json:"_serialized"`
			}
			_ = json.Unmarshal(g.ID, &obj)
			id = obj.Serialized
		}
		if !ValidGroupID(id) || seen[id] {
			continue
		}
		seen[id] = true
		name := strings.TrimSpace(g.Subject)
		if name == "" {
			name = strings.TrimSpace(g.Name)
		}
		if r := []rune(name); len(r) > 100 {
			name = string(r[:100])
		}
		out = append(out, Group{ID: id, Name: name})
	}
	return out, nil
}

var inviteLink = regexp.MustCompile(`^(?:https?://)?chat\.whatsapp\.com/(?:invite/)?([A-Za-z0-9]{10,40})/?$`)

// InviteCode: kode dari tautan undangan grup, mis. "https://chat.whatsapp.com/AbCdEf123456" → "AbCdEf123456".
// ok=false bila bukan tautan undangan grup WhatsApp. Parameter (?…) & spasi diabaikan.
func InviteCode(link string) (string, bool) {
	link = strings.TrimSpace(link)
	if i := strings.IndexAny(link, "?#"); i >= 0 {
		link = link[:i]
	}
	m := inviteLink.FindStringSubmatch(link)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// ErrBadInvite: tautan undangan tidak berlaku (salah, sudah direset admin grup, atau kedaluwarsa).
var ErrBadInvite = errors.New("tautan undangan grup tidak berlaku — minta tautan baru dari admin grup")

// JoinGroup memasukkan nomor pengirim (session aktif) ke grup lewat kode undangan, lalu mengembalikan ID & nama grup.
// Kalau nomor pengirim sudah ada di grup itu, tidak bergabung lagi.
func (c *Client) JoinGroup(ctx context.Context, code string) (Group, error) {
	session := esc(c.Session())
	// Info grup dulu (ID & nama) — sekaligus memeriksa tautan masih berlaku.
	var g Group
	var info json.RawMessage
	if err := c.do(ctx, http.MethodGet, "/api/"+session+"/groups/join-info?code="+url.QueryEscape(code), nil, &info); err == nil {
		if list, _ := parseGroups(append(append([]byte("["), info...), ']')); len(list) == 1 {
			g = list[0]
		}
	} else if !errors.Is(err, ErrNotFound) {
		if strings.Contains(err.Error(), "WAHA HTTP 4") {
			return Group{}, ErrBadInvite
		}
		return Group{}, err
	}
	if g.ID != "" {
		if mine, err := c.SessionGroups(ctx); err == nil {
			for _, x := range mine {
				if x.ID == g.ID {
					if g.Name == "" {
						g.Name = x.Name
					}
					return g, nil // sudah anggota
				}
			}
		}
	}
	var out struct {
		ID json.RawMessage `json:"id"`
	}
	if err := c.do(ctx, http.MethodPost, "/api/"+session+"/groups/join", map[string]string{"code": code}, &out); err != nil {
		if errors.Is(err, ErrNotFound) || strings.Contains(err.Error(), "WAHA HTTP 4") {
			return Group{}, ErrBadInvite
		}
		return Group{}, err
	}
	if g.ID == "" {
		if list, _ := parseGroups([]byte(`[{"id":` + string(nonEmpty(out.ID)) + `}]`)); len(list) == 1 {
			g.ID = list[0].ID
		}
	}
	if !ValidGroupID(g.ID) {
		return Group{}, errors.New("balasan WAHA tidak berisi ID grup")
	}
	if g.Name == "" {
		if mine, err := c.SessionGroups(ctx); err == nil {
			for _, x := range mine {
				if x.ID == g.ID {
					g.Name = x.Name
				}
			}
		}
	}
	return g, nil
}

func nonEmpty(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`""`)
	}
	return raw
}

// Version: versi server WAHA, mis. {Version: "2026.9.1", Engine: "WEBJS", Tier: "CORE"}.
type Version struct {
	Version string `json:"version"`
	Engine  string `json:"engine"`
	Tier    string `json:"tier"`
}

// ServerVersion membaca versi WAHA (GET /api/server/version; WAHA lama: GET /api/version).
func (c *Client) ServerVersion(ctx context.Context) (Version, error) {
	var v Version
	err := c.do(ctx, http.MethodGet, "/api/server/version", nil, &v)
	if errors.Is(err, ErrNotFound) {
		err = c.do(ctx, http.MethodGet, "/api/version", nil, &v)
	}
	if len(v.Version) > 40 {
		v.Version = v.Version[:40]
	}
	return v, err
}
