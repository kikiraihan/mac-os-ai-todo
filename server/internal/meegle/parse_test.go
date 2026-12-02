package meegle

import (
	"encoding/json"
	"testing"
	"time"
)

func TestParseMyWork(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	// Bentuk mirip `meegle mywork todo --format json`: {"list":[{work_item_info, state_info, ...}], "total": N}.
	raw := json.RawMessage(`{"list":[
		{"work_item_info":{"work_item_id":6012345678,"work_item_name":"Halaman login","work_item_type_key":"story",
			"project_simple_name":"tim web","priority":{"label":"P0"}},
		 "schedule_info":{"end_time":1765065600000},"state_info":{"end_state_key_name":"Dev"},"updated_at":1764900000000},
		{"work_item_info":{"work_item_id":"77","work_item_name":"Tanpa tenggat","work_item_type_key":"issue"}}
	],"total":2,"pagination":{"page_num":1}}`)
	items, unk := Parse(raw, "meegle.com", loc, false)
	if unk != nil || len(items) != 2 {
		t.Fatalf("items=%v unknown=%v", items, unk)
	}
	a := items[0]
	if a.ExternalID != "6012345678" || a.Key != "#6012345678" || a.Title != "Halaman login" || a.Priority != "high" || a.Done {
		t.Fatalf("item 1: %+v", a)
	}
	if a.URL != "https://meegle.com/tim%20web/story/detail/6012345678" {
		t.Fatalf("url: %s", a.URL)
	}
	if a.DueDate == nil || *a.DueDate != "2025-12-07" {
		t.Fatalf("tenggat: %v", a.DueDate)
	}
	if a.UpdatedAt != "1764900000000" {
		t.Fatalf("updated_at: %q", a.UpdatedAt)
	}
	b := items[1]
	if b.URL != "" || b.DueDate != nil || b.Priority != "" {
		t.Fatalf("item 2 (tanpa simple_name/tenggat): %+v", b)
	}

	// Dibungkus {"data": {...}} dan halaman done.
	items, _ = Parse(json.RawMessage(`{"data":{"list":[{"work_item_id":"9","name":"x","end_time":"2026-01-02 10:00"}]}}`), "", loc, true)
	if len(items) != 1 || !items[0].Done || *items[0].DueDate != "2026-01-02" {
		t.Fatalf("data.list: %+v", items)
	}

	// Halaman kosong: bukan format asing.
	if items, unk := Parse(json.RawMessage(`{"list":[],"total":0}`), "", loc, false); len(items) != 0 || unk != nil {
		t.Fatalf("kosong: %v %v", items, unk)
	}
	// Format asing: hanya nama field yang dilaporkan.
	_, unk = Parse(json.RawMessage(`{"list":[{"foo":{"bar":"rahasia"}}]}`), "", loc, false)
	if unk == nil || len(unk.Keys) != 2 || unk.Keys[0] != "foo" || unk.Keys[1] != "foo.bar" {
		t.Fatalf("unknown: %+v", unk)
	}
	// Host dengan path/skema tidak dipakai untuk tautan.
	if items, _ := Parse(raw, "evil.com/x", loc, false); items[0].URL != "" {
		t.Fatalf("host tidak valid dipakai: %s", items[0].URL)
	}
}

func TestValidHost(t *testing.T) {
	for h, ok := range map[string]bool{"meegle.com": true, "project.feishu.cn": true, "tenant.example.com:8443": true,
		"https://meegle.com": false, "meegle.com/x": false, "localhost": false, "": false, "a..b": false} {
		if ValidHost(h) != ok {
			t.Errorf("ValidHost(%q) != %v", h, ok)
		}
	}
}
