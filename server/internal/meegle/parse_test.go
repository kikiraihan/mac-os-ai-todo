package meegle

import (
	"encoding/json"
	"strings"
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
	items, unk := Parse(raw, "meegle.com", loc, false, nil)
	if unk != nil || len(items) != 2 {
		t.Fatalf("items=%v unknown=%v", items, unk)
	}
	a := items[0]
	if a.ExternalID != "6012345678" || a.Key != "#6012345678" || a.Title != "[p0][Dev] Halaman login" || a.Priority != "high" || a.Done {
		t.Fatalf("item 1: %+v", a)
	}
	if a.URL != "https://meegle.com/tim%20web/story/detail/6012345678" { // state_info tanpa key → tanpa activeStateId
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
	items, _ = Parse(json.RawMessage(`{"data":{"list":[{"work_item_id":"9","name":"x","end_time":"2026-01-02 10:00"}]}}`), "", loc, true, nil)
	if len(items) != 1 || !items[0].Done || *items[0].DueDate != "2026-01-02" {
		t.Fatalf("data.list: %+v", items)
	}

	// Halaman kosong: bukan format asing.
	if items, unk := Parse(json.RawMessage(`{"list":[],"total":0}`), "", loc, false, nil); len(items) != 0 || unk != nil {
		t.Fatalf("kosong: %v %v", items, unk)
	}
	// Format asing: hanya nama field yang dilaporkan.
	_, unk = Parse(json.RawMessage(`{"list":[{"foo":{"bar":"rahasia"}}]}`), "", loc, false, nil)
	if unk == nil || len(unk.Keys) != 2 || unk.Keys[0] != "foo" || unk.Keys[1] != "foo.bar" {
		t.Fatalf("unknown: %+v", unk)
	}
	// Host dengan path/skema tidak dipakai untuk tautan.
	if items, _ := Parse(raw, "evil.com/x", loc, false, nil); items[0].URL != "" {
		t.Fatalf("host tidak valid dipakai: %s", items[0].URL)
	}
}

// Contoh pemilik: judul "[priority][state][node owner] nama", tautan dengan activeStateId, blok info di detail.
func TestParseStateOwner(t *testing.T) {
	raw := json.RawMessage(`{"list":[{"work_item_info":{"work_item_id":24368313,"work_item_type_key":"story","project_simple_name":"spd",
		"work_item_name":"Settlement: Payment Link merchant_reff_no is always empty in the dashboard and the Get List Settlement API"},
		"priority":{"label":"P0"},
		"node_info":{"node_key":"state_2","node_name":"technical design","node_owners":[{"user_key":"7012","name_en":"bryant"}]}}]}`)
	items, unk := Parse(raw, "project.larksuite.com", time.UTC, false, nil)
	if unk != nil || len(items) != 1 {
		t.Fatalf("items=%v unknown=%v", items, unk)
	}
	it := items[0]
	wantTitle := "[p0][technical design][bryant] Settlement: Payment Link merchant_reff_no is always empty in the dashboard and the Get List Settlement API"
	wantURL := "https://project.larksuite.com/spd/story/detail/24368313?activeStateId=state_2"
	if it.Title != wantTitle || it.URL != wantURL {
		t.Fatalf("judul/url: %q %q", it.Title, it.URL)
	}
	if it.Info != wantURL+"\npriority: p0\nstate: technical design\nnode owner: bryant" || it.Priority != "high" {
		t.Fatalf("info: %q", it.Info)
	}

	// Variasi bentuk: current_nodes (array) + owners berupa teks; user_key angka tidak dianggap nama.
	raw = json.RawMessage(`{"list":[{"work_item_id":"5","name":"Bug","current_nodes":[{"state_key":"s1","name":"QA",
		"owners":["ana","7012345"]}]}]}`)
	items, _ = Parse(raw, "", time.UTC, false, nil)
	if items[0].Title != "[QA][ana] Bug" || items[0].Info != "state: QA\nnode owner: ana" {
		t.Fatalf("current_nodes: %+v", items[0])
	}
	// Tanpa info state/owner: judul apa adanya, nama di objek state tidak dipakai sebagai judul item.
	raw = json.RawMessage(`{"list":[{"work_item_info":{"work_item_id":"6","work_item_name":"Polos"},"state_info":{"name":"Done"}}]}`)
	if items, _ = Parse(raw, "", time.UTC, false, nil); items[0].Title != "[Done] Polos" {
		t.Fatalf("state_info: %q", items[0].Title)
	}
	// Judul panjang dipotong ke 200 karakter.
	// Contoh pemilik: [p0][development][kiki] payment link feature
	if got := Title("P0", "development", []string{"kiki"}, "payment link feature"); got != "[p0][development][kiki] payment link feature" {
		t.Fatalf("format judul: %q", got)
	}
	if got := Title("", "", nil, "  polos  "); got != "polos" {
		t.Fatalf("judul tanpa awalan: %q", got)
	}
	if got := []rune(Title("p1", "s", []string{"o"}, strings.Repeat("x", 300))); len(got) != 200 || got[199] != '…' {
		t.Fatalf("panjang judul: %d", len(got))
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

// Bentuk asli `meegle mywork todo` (Desember 2026): satu baris per node / sub-tugas, tanpa simple_name,
// prioritas, maupun owner; issue tanpa node memakai state_info.start_state_key_name.
func TestParseMyWorkNodes(t *testing.T) {
	row := func(id, name, typ, node, key, start string) string {
		return `{"node_info":{"node_name":"` + node + `","node_state_key":"` + key + `"},"project_key":"p1","project_name":"Proyek",
			"schedule":{"end_time":"","start_time":""},"state_info":{"end_state_key_name":"","start_state_key_name":"` + start + `"},
			"work_item_info":{"work_item_id":` + id + `,"work_item_name":"` + name + `","work_item_type_key":"` + typ + `"}}`
	}
	raw := json.RawMessage(`{"list":[` + strings.Join([]string{
		row("101", "Voucher Game", "story", "Web Frontend Development", "node_fe_dev_101", ""),
		row("101", "Voucher Game", "story", "Backend Development", "node_be_dev_101", ""),
		row("102", "Auto Settlement", "story", "Tech Design", "node_state_2_102", ""),
		row("102", "Auto Settlement ", "story", "", "state_2", ""),
		row("103", "Bug tombol Edit", "issue", "", "", "OPEN"),
	}, ",") + `],"session_id":"x","total":5}`)
	items, unk := Parse(raw, "project.larksuite.com", time.UTC, false, nil)
	if unk != nil || len(items) != 3 {
		t.Fatalf("items=%+v unknown=%v", items, unk)
	}
	want := []string{"[Web Frontend Development, Backend Development] Voucher Game", "[Tech Design] Auto Settlement", "[OPEN] Bug tombol Edit"}
	for i, w := range want {
		if items[i].Title != w || items[i].DueDate != nil {
			t.Fatalf("item %d: %+v", i, items[i])
		}
	}
	if items[1].Info != "state: Tech Design" {
		t.Fatalf("info: %q", items[1].Info)
	}
	if stateKey("node_state_2_102", "102") != "state_2" || stateKey("state_2", "102") != "state_2" || stateKey("node__102", "102") != "node__102" {
		t.Fatal("stateKey")
	}
}

// Detail dari `meegle workitem get --fields '["priority"]'` (bentuk asli, nama disamarkan) melengkapi baris mywork.
func TestParseWithDetail(t *testing.T) {
	detail := json.RawMessage(`{"work_item_attribute":{"owned_project":{"key":"p1","name":"Proyek","simple_name":"spapp"},
		"role_members":[{"key":"PM","members":[{"email":"pm@example.com","key":"7641927381405404696","name":"Bryant"}],"name":"Product manager"}],
		"work_item_id":"101","work_item_name":"Voucher Game","work_item_status":{"key":"y0J","name":"Tech Reviewing"},
		"work_item_type":{"key":"story","name":"Features"},"create_time":"2026-05-13T06:40:37Z"},
	 "work_item_current_node":[
		{"id":"be_dev","name":"Backend Development","owners":[{"email":"kiki@example.com","key":"7641926886729338394","name":"Kiki "}]},
		{"id":"fe_dev","name":"Web Frontend Development","owners":[{"email":"sinta@example.com","key":"1","name":"Sinta"}]}],
	 "work_item_fields":[{"key":"priority","name":"Priority","value":{"label":"P0","value":"0"}}]}`)
	d, ok := ParseDetail(detail)
	if !ok || d.ID != "101" || d.Simple != "spapp" || d.Priority != "P0" || len(d.Nodes) != 2 || d.Nodes[0].Owners[0].Name != "Kiki" {
		t.Fatalf("detail: %+v", d)
	}
	issue, _ := ParseDetail(json.RawMessage(`{"work_item_attribute":{"owned_project":{"simple_name":"spb"},"work_item_id":"103",
		"work_item_status":{"name":"Open"},"work_item_type":{"key":"issue"}},"work_item_current_node":[],
		"work_item_fields":[{"key":"current_status_operator","value":[{"name":"Budi"}]},{"key":"priority","value":{"label":"P2"}}]}`))
	raw := json.RawMessage(`{"list":[
		{"node_info":{"node_name":"Backend Development","node_state_key":"node_be_dev_101"},"project_key":"p1",
		 "work_item_info":{"work_item_id":101,"work_item_name":"Voucher Game","work_item_type_key":"story"}},
		{"node_info":{"node_name":"","node_state_key":""},"state_info":{"start_state_key_name":"OPEN"},"project_key":"p2",
		 "work_item_info":{"work_item_id":103,"work_item_name":"Bug","work_item_type_key":"issue"}},
		{"node_info":{"node_name":"QA","node_state_key":""},"work_item_info":{"work_item_id":104,"work_item_name":"Tanpa detail"}}]}`)
	items, _ := Parse(raw, "project.larksuite.com", time.UTC, false, map[string]Detail{d.ID: d, issue.ID: issue})
	a := items[0]
	if a.Title != "[p0][Backend Development][Kiki] Voucher Game" || a.Priority != "high" ||
		a.URL != "https://project.larksuite.com/spapp/story/detail/101?activeStateId=be_dev" {
		t.Fatalf("item dengan detail: %+v", a)
	}
	if !strings.HasPrefix(a.Info, a.URL+"\npriority: p0\nstate: Backend Development\nnode owner: Kiki\ncreated: 2026-05-13\non going: ") ||
		a.Parts.Created != "2026-05-13T06:40:37Z" {
		t.Fatalf("info: %q", a.Info)
	}
	if b := items[1]; b.Title != "[p2][OPEN][Budi] Bug" || b.URL != "https://project.larksuite.com/spb/issue/detail/103" {
		t.Fatalf("issue: %+v", b)
	}
	if c := items[2]; c.Title != "[QA] Tanpa detail" || c.URL != "" {
		t.Fatalf("tanpa detail: %+v", c)
	}
}

func TestParseSelf(t *testing.T) {
	for raw, want := range map[string]string{
		`{"name":"Kiki","user_key":"76","email":"k@example.com"}`: "Kiki/76",
		`{"data":{"user":{"name_en":"Kiki R","key":"77"}}}`:       "Kiki R/77",
		`[{"name":"Kiki","userkey":"78"}]`:                        "Kiki/78",
		`{"authenticated":true}`:                                  "/",
	} {
		p, _ := ParseSelf(json.RawMessage(raw))
		if p.Name+"/"+p.Key != want {
			t.Fatalf("%s → %+v", raw, p)
		}
	}
}
