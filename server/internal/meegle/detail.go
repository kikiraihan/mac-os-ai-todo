package meegle

import (
	"bytes"
	"encoding/json"
	"strings"

	"aitodo/server/internal/core"
)

// Detail: isi `meegle workitem get --project-key … --fields '["priority"]' --format json` untuk satu work item.
// Output `mywork todo` tidak berisi prioritas, node owner, maupun simple_name (untuk tautan), jadi aplikasi Mac
// mengambilnya per item lalu mengirim output mentahnya bersama halaman mywork.
type Detail struct {
	ID       string
	Simple   string
	Project  string
	TypeKey  string
	TypeName string
	Priority string
	Status   string
	// Created: waktu item dibuat (work_item_attribute.create_time), RFC3339 UTC.
	Created string
	Nodes   []Node
	// CurrentOwners: field "current_status_operator" (owner saat ini, untuk item tanpa node, mis. issue).
	CurrentOwners []core.ExternalPerson
}

// Node: node yang sedang berjalan (work_item_current_node) beserta owner-nya.
type Node struct {
	ID     string
	Name   string
	Owners []core.ExternalPerson
}

// ParseDetail membaca satu output `workitem get`; ok=false kalau id tidak ditemukan.
func ParseDetail(raw json.RawMessage) (Detail, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v map[string]any
	if dec.Decode(&v) != nil {
		return Detail{}, false
	}
	if d, ok := v["data"].(map[string]any); ok { // jaga-jaga kalau dibungkus {"data": …}
		v = d
	}
	attr, _ := v["work_item_attribute"].(map[string]any)
	var d Detail
	d.ID = scalar(attr["work_item_id"])
	if d.ID == "" {
		return d, false
	}
	d.Created = timestamp(scalar(attr["create_time"]))
	if p, ok := attr["owned_project"].(map[string]any); ok {
		d.Simple = scalar(p["simple_name"])
		d.Project = scalar(p["name"])
	}
	if t, ok := attr["work_item_type"].(map[string]any); ok {
		d.TypeKey = scalar(t["key"])
		d.TypeName = scalar(t["name"])
	}
	if s, ok := attr["work_item_status"].(map[string]any); ok {
		d.Status = scalar(s["name"])
	}
	nodes, _ := v["work_item_current_node"].([]any)
	for _, n := range nodes {
		m, ok := n.(map[string]any)
		if !ok {
			continue
		}
		d.Nodes = append(d.Nodes, Node{ID: scalar(m["id"]), Name: scalar(m["name"]), Owners: people(m["owners"])})
	}
	fields, _ := v["work_item_fields"].([]any)
	for _, f := range fields {
		m, ok := f.(map[string]any)
		if !ok {
			continue
		}
		switch scalar(m["key"]) {
		case "priority":
			d.Priority = priorityLabel([]map[string]any{{"priority": m["value"]}})
		case "current_status_operator":
			d.CurrentOwners = people(m["value"])
		}
	}
	return d, true
}

var nameKeysNoEmail = []string{"name_en", "name", "en_name", "username", "name_cn", "display_name"}

// people: orang dari array objek pengguna {name, email, key}; nama berupa angka (user_key) tidak dipakai.
// Email tidak disimpan.
func people(v any) []core.ExternalPerson {
	list, _ := v.([]any)
	var out []core.ExternalPerson
	for _, p := range list {
		var n, k string
		switch x := p.(type) {
		case map[string]any:
			n = scalarOf(x, nameKeysNoEmail)
			k = scalarOf(x, []string{"key", "user_key", "userkey"})
		default:
			n = scalar(x)
		}
		if n = strings.Join(strings.Fields(n), " "); n != "" && !isNumeric(n) {
			out = append(out, core.ExternalPerson{Name: n, Key: k})
		}
	}
	return out
}

// ParseSelf membaca output `meegle user me --format json`: pengguna sendiri (nama + user_key) untuk
// pilihan "sembunyikan owner kalau saya sendiri". ok=false kalau tidak ditemukan.
func ParseSelf(raw json.RawMessage) (core.ExternalPerson, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil {
		return core.ExternalPerson{}, false
	}
	return findSelf(v, 0)
}

// findSelf: objek pertama (sampai kedalaman 3) yang punya key/user_key + nama.
func findSelf(v any, depth int) (core.ExternalPerson, bool) {
	if depth > 3 {
		return core.ExternalPerson{}, false
	}
	switch x := v.(type) {
	case []any:
		if len(x) > 0 {
			return findSelf(x[0], depth+1)
		}
	case map[string]any:
		k := scalarOf(x, []string{"user_key", "userkey", "key"})
		n := strings.Join(strings.Fields(scalarOf(x, nameKeysNoEmail)), " ")
		if k != "" && n != "" && !isNumeric(n) {
			return core.ExternalPerson{Name: n, Key: k}, true
		}
		for _, sub := range []string{"data", "user", "user_info", "result"} {
			if p, ok := findSelf(x[sub], depth+1); ok {
				return p, true
			}
		}
	}
	return core.ExternalPerson{}, false
}

// apply melengkapi satu item mywork dengan detailnya: prioritas, tautan (simple_name), state bila kosong,
// dan node owner — owner node milik baris mywork itu (dicocokkan lewat key node), kalau tidak ada: semua
// node yang berjalan, lalu "current owner".
func (d Detail) apply(e *entry) {
	if e.simple == "" {
		e.simple = d.Simple
	}
	if e.typ == "" {
		e.typ = d.TypeKey
	}
	e.typeName = d.TypeName
	if d.Created != "" {
		e.created = d.Created
	}
	if e.project == "" {
		e.project = d.Project
	}
	if e.prio == "" {
		e.prio = d.Priority
	}
	if len(e.states) == 0 {
		for _, n := range d.Nodes {
			e.states = appendUnique(e.states, n.Name)
		}
		if len(e.states) == 0 {
			e.states = appendUnique(e.states, d.Status)
		}
	}
	if e.key == "" && len(d.Nodes) > 0 {
		e.key = d.Nodes[0].ID
	}
	if len(e.owners) > 0 {
		return
	}
	for _, n := range d.Nodes {
		for _, k := range e.keys {
			if n.ID != "" && n.ID == k {
				for _, o := range n.Owners {
					e.addOwner(o)
				}
			}
		}
	}
	if len(e.owners) == 0 {
		for _, n := range d.Nodes {
			for _, o := range n.Owners {
				e.addOwner(o)
			}
		}
	}
	if len(e.owners) == 0 {
		for _, o := range d.CurrentOwners {
			e.addOwner(o)
		}
	}
}
