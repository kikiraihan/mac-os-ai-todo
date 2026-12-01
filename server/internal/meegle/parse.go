// Package meegle membaca output JSON `meegle mywork todo` (meegle-cli) menjadi item impor.
//
// Aplikasi Mac menjalankan meegle-cli dengan login pengguna sendiri lalu mengirim output
// mentahnya ke server (POST /api/integrations/meegle/sync). Parsing sengaja di server: bentuk
// respons Meegle tidak didokumentasikan lengkap, jadi pembacanya toleran (beberapa nama field
// dicoba) dan bisa diperbaiki cukup dengan deploy server, tanpa rilis aplikasi Mac.
package meegle

import (
	"bytes"
	"encoding/json"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"aitodo/server/internal/core"
)

// Nama field yang dicoba, berurutan (yang pertama ada dipakai).
var (
	idKeys      = []string{"work_item_id", "id"}
	nameKeys    = []string{"work_item_name", "name"}
	typeKeys    = []string{"work_item_type_key", "work_item_type", "type_key"}
	simpleKeys  = []string{"project_simple_name", "simple_name"}
	updatedKeys = []string{"updated_at", "update_time", "updated_time", "modify_time"}
	dueKeys     = []string{"end_time", "plan_end_time", "estimate_end_date", "expected_end_time", "deadline", "due_date",
		"finish_time", "schedule_end_time"}
	// Objek yang mungkin membungkus field di atas (selain item itu sendiri).
	nestedKeys = []string{"work_item_info", "schedule_info", "schedule", "project_info", "state_info"}
)

var hostRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+(:[0-9]{1,5})?$`)

// ValidHost: domain (opsional port) tanpa skema/path, mis. "meegle.com" atau "project.feishu.cn".
func ValidHost(h string) bool { return len(h) <= 253 && hostRe.MatchString(h) }

// Unknown: daftar item ada tetapi id/judulnya tidak ditemukan. Keys = nama field yang terlihat
// (tanpa nilai — isinya data kerja pengguna) supaya pembaca bisa diperbaiki.
type Unknown struct {
	Keys []string `json:"keys"`
}

// Parse membaca satu halaman output `meegle mywork todo --format json`.
// done = halaman dari --action done (item sudah selesai di Meegle).
func Parse(raw json.RawMessage, host string, loc *time.Location, done bool) ([]core.ExternalItem, *Unknown) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil {
		return nil, &Unknown{}
	}
	list := findList(v, 0)
	var out []core.ExternalItem
	var unknown *Unknown
	for _, el := range list {
		m, ok := el.(map[string]any)
		if !ok {
			continue
		}
		scopes := scopesOf(m)
		id := firstString(scopes, idKeys)
		name := firstString(scopes, nameKeys)
		if id == "" || name == "" {
			if unknown == nil {
				unknown = &Unknown{Keys: keysOf(m)}
			}
			continue
		}
		it := core.ExternalItem{ExternalID: id, Key: "#" + id, Title: name, Done: done, UpdatedAt: firstString(scopes, updatedKeys)}
		if typ, simple := firstString(scopes, typeKeys), firstString(scopes, simpleKeys); typ != "" && simple != "" && ValidHost(host) {
			it.URL = "https://" + host + "/" + url.PathEscape(simple) + "/" + url.PathEscape(typ) + "/detail/" + url.PathEscape(id)
		}
		if due, ok := dueDate(scopes, loc); ok {
			it.DueDate = &due
		}
		it.Priority = priority(scopes)
		out = append(out, it)
	}
	if len(out) > 0 {
		unknown = nil
	}
	return out, unknown
}

// findList mencari array item: v sendiri, atau di bawah list / items / data / work_items.
func findList(v any, depth int) []any {
	if depth > 4 {
		return nil
	}
	switch x := v.(type) {
	case []any:
		return x
	case map[string]any:
		for _, k := range []string{"list", "items", "work_items", "data", "result"} {
			if l := findList(x[k], depth+1); l != nil {
				return l
			}
		}
	}
	return nil
}

func scopesOf(m map[string]any) []map[string]any {
	scopes := []map[string]any{m}
	for _, k := range nestedKeys {
		if n, ok := m[k].(map[string]any); ok {
			scopes = append(scopes, n)
		}
	}
	// work_item_info lebih dulu dari item luar (nama field yang sama, arti lebih tepat).
	if len(scopes) > 1 {
		if _, ok := m["work_item_info"].(map[string]any); ok {
			scopes[0], scopes[1] = scopes[1], scopes[0]
		}
	}
	return scopes
}

func scalar(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case json.Number:
		return x.String()
	case bool:
		return strconv.FormatBool(x)
	}
	return ""
}

func firstString(scopes []map[string]any, keys []string) string {
	for _, k := range keys {
		for _, s := range scopes {
			if v := scalar(s[k]); v != "" && v != "0" {
				return v
			}
		}
	}
	return ""
}

// dueDate: stempel milidetik/detik atau teks "YYYY-MM-DD…" → tanggal lokal pengguna.
func dueDate(scopes []map[string]any, loc *time.Location) (string, bool) {
	raw := firstString(scopes, dueKeys)
	if raw == "" {
		return "", false
	}
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		switch {
		case n > 1e12:
			return time.UnixMilli(n).In(loc).Format("2006-01-02"), true
		case n > 1e9:
			return time.Unix(n, 0).In(loc).Format("2006-01-02"), true
		}
		return "", false
	}
	if len(raw) >= 10 {
		if _, err := time.Parse("2006-01-02", raw[:10]); err == nil {
			return raw[:10], true
		}
	}
	return "", false
}

// priority: P0/P1 → high, P3+ → low, lainnya kosong (pakai bawaan).
func priority(scopes []map[string]any) string {
	var label string
	for _, s := range scopes {
		switch x := s["priority"].(type) {
		case map[string]any:
			for _, k := range []string{"label", "name", "value"} {
				if label = scalar(x[k]); label != "" {
					break
				}
			}
		default:
			label = scalar(x)
		}
		if label != "" {
			break
		}
	}
	switch strings.ToUpper(strings.TrimSpace(label)) {
	case "P0", "P1", "0", "1":
		return "high"
	case "P3", "P4", "3", "4":
		return "low"
	}
	return ""
}

func keysOf(m map[string]any) []string {
	var keys []string
	for k, v := range m {
		keys = append(keys, k)
		if n, ok := v.(map[string]any); ok {
			for nk := range n {
				keys = append(keys, k+"."+nk)
			}
		}
	}
	sort.Strings(keys)
	if len(keys) > 60 {
		keys = keys[:60]
	}
	return keys
}
