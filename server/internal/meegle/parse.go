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
	createdKeys = []string{"create_time", "created_at", "created_time"}
	dueKeys     = []string{"end_time", "plan_end_time", "estimate_end_date", "expected_end_time", "deadline", "due_date",
		"finish_time", "schedule_end_time"}
	// Objek yang mungkin membungkus field di atas (selain item itu sendiri).
	nestedKeys = []string{"work_item_info", "schedule_info", "schedule", "project_info", "state_info"}

	// State / node saat ini & pemiliknya (node owner). Dicari di objek-objek ini (yang pertama ada),
	// termasuk elemen pertama array current_nodes / nodes.
	stateScopeKeys = []string{"node_info", "current_node", "current_nodes", "state_info", "nodes", "work_item_status", "status"}
	stateNameKeys  = []string{"node_name", "state_name", "end_state_key_name", "start_state_key_name", "state_key_name", "name"}
	stateKeyKeys   = []string{"node_key", "node_state_key", "state_key", "node_id", "state_id", "id", "key"}
	ownerKeys      = []string{"node_owners", "owners", "owner", "assignee", "operators", "current_owners"}
	personKeys     = []string{"name_en", "name", "en_name", "username", "name_cn", "display_name", "email"}
)

var hostRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+(:[0-9]{1,5})?$`)

// ValidHost: domain (opsional port) tanpa skema/path, mis. "meegle.com" atau "project.feishu.cn".
func ValidHost(h string) bool { return len(h) <= 253 && hostRe.MatchString(h) }

// Unknown: daftar item ada tetapi id/judulnya tidak ditemukan. Keys = nama field yang terlihat
// (tanpa nilai — isinya data kerja pengguna) supaya pembaca bisa diperbaiki.
type Unknown struct {
	Keys []string `json:"keys"`
}

// entry: satu work item selama dibaca (gabungan semua barisnya).
type entry struct {
	id, name, typ, typeName, simple, project, prio, key, updated, created string
	states, keys                                                          []string
	owners                                                                []core.ExternalPerson
	due                                                                   *string
}

// addOwner: tambah orang kalau belum ada (dicocokkan lewat key, atau nama kalau key kosong).
func (e *entry) addOwner(p core.ExternalPerson) {
	if p.Name == "" {
		return
	}
	for _, o := range e.owners {
		if (p.Key != "" && o.Key == p.Key) || o.Name == p.Name {
			return
		}
	}
	e.owners = append(e.owners, p)
}

func (e *entry) ownerNames() []string {
	var out []string
	for _, o := range e.owners {
		out = append(out, o.Name)
	}
	return out
}

// Parse membaca satu halaman output `meegle mywork todo --format json`.
// done = halaman dari --action done (item sudah selesai di Meegle).
// details (boleh nil) = hasil ParseDetail per id work item: prioritas, node owner, simple_name.
func Parse(raw json.RawMessage, host string, loc *time.Location, done bool, details map[string]Detail) ([]core.ExternalItem, *Unknown) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil {
		return nil, &Unknown{}
	}
	list := findList(v, 0)
	// Satu work item bisa muncul berkali-kali (satu baris per node / sub-tugas yang ditugaskan kepadamu):
	// digabung jadi satu todo, state-nya disambung ("Web Frontend Development, Backend Development").
	var entries []*entry
	byID := map[string]*entry{}
	var unknown *Unknown
	for _, el := range list {
		m, ok := el.(map[string]any)
		if !ok {
			continue
		}
		scopes := scopesOf(m)
		own := scopes[:min(2, len(scopes))] // work_item_info + item: id/nama tidak diambil dari objek state/jadwal
		if _, ok := m["work_item_info"].(map[string]any); !ok {
			own = scopes[:1]
		}
		id := firstString(own, idKeys)
		name := firstString(own, nameKeys)
		if id == "" || name == "" {
			if unknown == nil {
				unknown = &Unknown{Keys: keysOf(m)}
			}
			continue
		}
		st := stateOf(m)
		e := byID[id]
		if e == nil {
			e = &entry{id: id, name: name}
			byID[id] = e
			entries = append(entries, e)
		}
		if e.typ == "" {
			e.typ = firstString(own, typeKeys)
		}
		if e.simple == "" {
			e.simple = firstString(own, simpleKeys)
		}
		if e.project == "" {
			e.project = scalar(m["project_name"])
		}
		if e.prio == "" {
			e.prio = priorityLabel(scopes)
		}
		if k := stateKey(st.Key, id); k != "" {
			e.keys = appendUnique(e.keys, k)
			if e.key == "" {
				e.key = k
			}
		}
		if e.updated == "" {
			e.updated = firstString(scopes, updatedKeys)
		}
		if e.created == "" {
			e.created = timestamp(firstString(own, createdKeys))
		}
		e.states = appendUnique(e.states, st.Name)
		for _, o := range st.Owners {
			e.addOwner(core.ExternalPerson{Name: o})
		}
		if due, ok := dueDate(scopes, loc); ok && e.due == nil {
			e.due = &due
		}
	}
	out := make([]core.ExternalItem, 0, len(entries))
	for _, e := range entries {
		if d, ok := details[e.id]; ok {
			d.apply(e)
		}
		state := strings.Join(e.states, ", ")
		typ := e.typeName
		if typ == "" {
			typ = e.typ
		}
		parts := &core.ExternalParts{Name: strings.Join(strings.Fields(e.name), " "), Priority: e.prio, State: state,
			Owners: e.owners, ID: e.id, Type: typ, Project: e.project, Created: e.created}
		if e.due != nil {
			parts.Due = *e.due
		}
		// Judul bawaan; pemanggil (sinkron) menyusun ulang dengan format pilihan pengguna dari Parts.
		it := core.ExternalItem{ExternalID: e.id, Key: "#" + e.id, Done: done, Parts: parts,
			Title:     core.RenderTitle(*parts, core.DefaultTitleFormat(), core.ExternalPerson{}),
			UpdatedAt: e.updated, DueDate: e.due, Priority: priority(e.prio)}
		if e.typ != "" && e.simple != "" && ValidHost(host) {
			it.URL = "https://" + host + "/" + url.PathEscape(e.simple) + "/" + url.PathEscape(e.typ) + "/detail/" + url.PathEscape(e.id)
			if e.key != "" {
				it.URL += "?activeStateId=" + url.QueryEscape(e.key)
			}
		}
		parts.URL = it.URL
		// Blok info bawaan; pemanggil (sinkron) menyusun ulang dengan format pilihan pengguna dari Parts.
		it.Info = core.RenderInfo(*parts, core.DefaultInfoFormat(), time.Now(), loc)
		out = append(out, it)
	}
	if len(out) > 0 {
		unknown = nil
	}
	return out, unknown
}

func appendUnique(list []string, v string) []string {
	if v == "" {
		return list
	}
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

// stateKey: key node untuk ?activeStateId=. mywork menulisnya "node_<key>_<id work item>"
// (mis. "node_state_2_24368313" → "state_2"); bentuk lain dipakai apa adanya.
func stateKey(k, id string) string {
	if strings.HasPrefix(k, "node_") && strings.HasSuffix(k, "_"+id) && len(k) > len("node_")+len(id)+1 {
		return strings.TrimSuffix(strings.TrimPrefix(k, "node_"), "_"+id)
	}
	return k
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

// timestamp: stempel milidetik/detik atau teks RFC3339 / "YYYY-MM-DD" → RFC3339 UTC; kosong kalau tidak dikenali.
func timestamp(raw string) string {
	if raw == "" {
		return ""
	}
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		switch {
		case n > 1e12:
			return time.UnixMilli(n).UTC().Format(time.RFC3339)
		case n > 1e9:
			return time.Unix(n, 0).UTC().Format(time.RFC3339)
		}
		return ""
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC().Format(time.RFC3339)
	}
	if len(raw) >= 10 {
		if t, err := time.Parse("2006-01-02", raw[:10]); err == nil {
			return t.Format(time.RFC3339)
		}
	}
	return ""
}

// priorityLabel: label prioritas Meegle apa adanya (mis. "P0"), dari teks atau objek {label|name|value}.
func priorityLabel(scopes []map[string]any) string {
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
	return label
}

// priority: label Meegle → prioritas todo. P0/P1 → high, P3+ → low, lainnya kosong (pakai bawaan).
func priority(label string) string {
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

// State: node / state saat ini & node owner-nya.
type State struct {
	Name   string
	Key    string
	Owners []string
}

func stateOf(m map[string]any) State {
	var scopes []map[string]any
	add := func(v any) {
		switch x := v.(type) {
		case map[string]any:
			scopes = append(scopes, x)
		case []any:
			if len(x) > 0 {
				if n, ok := x[0].(map[string]any); ok {
					scopes = append(scopes, n)
				}
			}
		}
	}
	containers := []map[string]any{m}
	if info, ok := m["work_item_info"].(map[string]any); ok {
		containers = append(containers, info)
	}
	for _, c := range containers {
		for _, k := range stateScopeKeys {
			add(c[k])
		}
	}
	var st State
	for _, s := range scopes {
		if st.Name == "" {
			st.Name = scalarOf(s, stateNameKeys)
		}
		if st.Key == "" {
			st.Key = scalarOf(s, stateKeyKeys)
		}
		if len(st.Owners) == 0 {
			st.Owners = owners(s)
		}
	}
	if len(st.Owners) == 0 { // owner kadang langsung di item
		for _, c := range containers {
			if st.Owners = owners(c); len(st.Owners) > 0 {
				break
			}
		}
	}
	return st
}

func scalarOf(m map[string]any, keys []string) string {
	for _, k := range keys {
		if v := scalar(m[k]); v != "" {
			return v
		}
	}
	return ""
}

// owners: daftar nama dari owners/node_owners (teks, objek pengguna, atau array keduanya).
func owners(m map[string]any) []string {
	for _, k := range ownerKeys {
		var out []string
		addPerson := func(v any) {
			var n string
			switch x := v.(type) {
			case map[string]any:
				n = scalarOf(x, personKeys)
			default:
				n = scalar(x)
			}
			// user_key Meegle berupa angka panjang — bukan nama, jangan ditampilkan.
			if n != "" && !isNumeric(n) {
				for _, o := range out {
					if o == n {
						return
					}
				}
				out = append(out, n)
			}
		}
		switch x := m[k].(type) {
		case []any:
			for _, v := range x {
				addPerson(v)
			}
		case nil:
		default:
			addPerson(x)
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}

func isNumeric(s string) bool {
	_, err := strconv.ParseInt(s, 10, 64)
	return err == nil
}

// Title: "[priority][state][node owner] judul" (format bawaan, bagian yang kosong dilewati), maks. 200 karakter.
// Prioritas ditulis huruf kecil (mis. "p0"); state & owner apa adanya dari Meegle. Format pilihan pengguna:
// core.RenderTitle.
func Title(prio, state string, owners []string, name string) string {
	p := core.ExternalParts{Name: name, Priority: prio, State: state}
	for _, o := range owners {
		p.Owners = append(p.Owners, core.ExternalPerson{Name: o})
	}
	return core.RenderTitle(p, core.DefaultTitleFormat(), core.ExternalPerson{})
}

// Info: blok detail milik Meegle di awal detail todo (tautan, priority, state, node owner).
func Info(link, prio, state string, owners []string) string {
	var lines []string
	if link != "" {
		lines = append(lines, link)
	}
	if prio != "" {
		lines = append(lines, "priority: "+strings.ToLower(prio))
	}
	if state != "" {
		lines = append(lines, "state: "+state)
	}
	if len(owners) > 0 {
		lines = append(lines, "node owner: "+strings.Join(owners, ", "))
	}
	return strings.Join(lines, "\n")
}
