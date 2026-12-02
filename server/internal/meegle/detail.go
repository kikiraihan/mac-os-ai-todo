package meegle

import (
	"bytes"
	"encoding/json"
	"strings"
)

// Detail: isi `meegle workitem get --project-key … --fields '["priority"]' --format json` untuk satu work item.
// Output `mywork todo` tidak berisi prioritas, node owner, maupun simple_name (untuk tautan), jadi aplikasi Mac
// mengambilnya per item lalu mengirim output mentahnya bersama halaman mywork.
type Detail struct {
	ID       string
	Simple   string
	TypeKey  string
	Priority string
	Status   string
	Nodes    []Node
	// CurrentOwners: field "current_status_operator" (owner saat ini, untuk item tanpa node, mis. issue).
	CurrentOwners []string
}

// Node: node yang sedang berjalan (work_item_current_node) beserta owner-nya.
type Node struct {
	ID     string
	Name   string
	Owners []string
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
	if p, ok := attr["owned_project"].(map[string]any); ok {
		d.Simple = scalar(p["simple_name"])
	}
	if t, ok := attr["work_item_type"].(map[string]any); ok {
		d.TypeKey = scalar(t["key"])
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

// people: nama dari array objek pengguna {name, email, key}; user_key angka tidak dipakai.
func people(v any) []string {
	list, _ := v.([]any)
	var out []string
	for _, p := range list {
		var n string
		switch x := p.(type) {
		case map[string]any:
			n = scalarOf(x, personKeys)
		default:
			n = scalar(x)
		}
		if n = strings.Join(strings.Fields(n), " "); n != "" && !isNumeric(n) {
			out = appendUnique(out, n)
		}
	}
	return out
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
					e.owners = appendUnique(e.owners, o)
				}
			}
		}
	}
	if len(e.owners) == 0 {
		for _, n := range d.Nodes {
			for _, o := range n.Owners {
				e.owners = appendUnique(e.owners, o)
			}
		}
	}
	if len(e.owners) == 0 {
		e.owners = d.CurrentOwners
	}
}
