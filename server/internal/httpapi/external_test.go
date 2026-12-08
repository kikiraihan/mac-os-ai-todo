package httpapi

import (
	"fmt"
	"strings"
	"testing"
)

// Impor satu arah work item Meegle lewat MCP (sync_external_todos).
func TestMCPSyncExternalTodos(t *testing.T) {
	s, h := newTestServer(t)
	mkUser(t, s, "budi")
	mkUser(t, s, "siti")
	web := login(t, h, "budi")
	_, out := web.do("POST", "/api/mcp/tokens", map[string]any{"name": "Claude Code", "write": true}, true)
	rw := &mcpClient{t: t, h: h, token: out["token"].(string)}

	items := []map[string]any{
		{"external_id": "1001", "key": "STORY-1", "url": "https://project.example.com/story/1001", "title": "Halaman login",
			"notes": "dari sprint 3", "due_date": "2026-12-05", "priority": "high", "updated_at": "100"},
		{"external_id": "1002", "title": "Sudah beres", "done": true, "updated_at": "100"},
	}
	// Belum diaktifkan pengguna → ditolak.
	if _, isErr, text := rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": items}); !isErr {
		t.Fatalf("harus ditolak sebelum diaktifkan: %s", text)
	}
	if code, out := web.do("PUT", "/api/me/prefs", map[string]any{"meegle": true}, true); code != 200 ||
		out["prefs"].(map[string]any)["meegle"] != true {
		t.Fatalf("aktifkan: %d %v", code, out)
	}

	res, isErr, text := rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": items})
	if isErr {
		t.Fatalf("impor: %s", text)
	}
	sum := res["summary"].(map[string]any)
	if sum["created"] != 1.0 || sum["skipped"] != 1.0 {
		t.Fatalf("ringkasan impor pertama: %v", res)
	}
	todoID := int64(res["results"].([]any)[0].(map[string]any)["todo_id"].(float64))

	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	todos := out["todos"].([]any)
	if len(todos) != 1 {
		t.Fatalf("todo: %v", todos)
	}
	td := todos[0].(map[string]any)
	ext := td["external"].([]any)[0].(map[string]any)
	if td["source"] != "meegle" || td["list"] != "Meegle" || td["priority"] != "high" || td["dueDate"] != "2026-12-05" ||
		ext["key"] != "STORY-1" || ext["provider"] != "meegle" {
		t.Fatalf("isi todo: %v", td)
	}

	// Impor ulang tanpa perubahan tidak menyentuh apa pun.
	res, _, _ = rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": items[:1]})
	if res["results"].([]any)[0].(map[string]any)["action"] != "unchanged" {
		t.Fatalf("tidak berubah: %v", res)
	}

	// Pengguna mengubah judul, detail & prioritas: judul kembali mengikuti Meegle, detail & prioritas tetap milik pengguna.
	web.do("PUT", "/api/todos/"+itoa(todoID), map[string]any{"notes": "catatanku", "priority": "low", "title": "Judul lokal"}, true)
	res, _, _ = rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": items[:1]})
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	td = out["todos"].([]any)[0].(map[string]any)
	if res["results"].([]any)[0].(map[string]any)["action"] != "updated" || td["title"] != "Halaman login" || td["notes"] != "catatanku" {
		t.Fatalf("judul milik Meegle: %v %v", res, td)
	}

	const marker = "----- sync from meegle -----"
	block := func(info any) string { return marker + "\n" + info.(string) + "\n----- end sync -----" }
	// Berubah di Meegle: judul, tenggat & blok info ikut (blok info di bawah pemisah, catatan pengguna di atas), prioritas tetap.
	changed := map[string]any{"external_id": "1001", "title": "[technical design] [bryant] Halaman login v2", "due_date": "2026-12-09",
		"notes": "x", "priority": "high", "updated_at": "200",
		"info": "https://project.example.com/story/1001?activeStateId=state_2\nstate: technical design\nnode owner: bryant"}
	res, _, _ = rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": []any{changed}})
	if res["results"].([]any)[0].(map[string]any)["action"] != "updated" {
		t.Fatalf("diperbarui: %v", res)
	}
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	td = out["todos"].([]any)[0].(map[string]any)
	if td["title"] != "[technical design] [bryant] Halaman login v2" || td["dueDate"] != "2026-12-09" || td["priority"] != "low" ||
		td["notes"] != "catatanku\n\n"+block(changed["info"]) {
		t.Fatalf("pemilik field: %v", td)
	}
	// Pengguna menulis di atas & di bawah blok dan mengubah isi blok: atas & bawah tetap, isi blok kembali ke data Meegle.
	edited := "catatanku\nbaris baru\n\n" + marker + "\nubahan yang akan ditimpa\n----- end sync -----\n\ncatatan bawah"
	web.do("PUT", "/api/todos/"+itoa(todoID), map[string]any{"notes": edited}, true)
	rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": []any{changed}})
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	if n := out["todos"].([]any)[0].(map[string]any)["notes"]; n != "catatanku\nbaris baru\n\n"+block(changed["info"])+"\n\ncatatan bawah" {
		t.Fatalf("hanya isi di antara garis yang disinkron: %q", n)
	}
	web.do("PUT", "/api/todos/"+itoa(todoID), map[string]any{"notes": "catatanku\n\n" + block(changed["info"])}, true)
	// State & node owner berubah (updated_at sama pun tetap terbaca): judul & blok info diganti, catatan pengguna utuh.
	changed["title"] = "[code review] [sinta] Halaman login v2"
	changed["info"] = "https://project.example.com/story/1001?activeStateId=state_3\nstate: code review\nnode owner: sinta"
	rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": []any{changed}})
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	td = out["todos"].([]any)[0].(map[string]any)
	if td["title"] != "[code review] [sinta] Halaman login v2" || td["notes"] != "catatanku\n\n"+block(changed["info"]) {
		t.Fatalf("state berubah: %v", td)
	}

	// Selesai di Meegle → todo selesai; dibuka lagi di sana tidak membuka todo.
	changed["done"], changed["updated_at"] = true, "300"
	res, _, _ = rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": []any{changed}})
	if res["results"].([]any)[0].(map[string]any)["action"] != "completed" {
		t.Fatalf("selesai: %v", res)
	}
	changed["done"], changed["updated_at"] = false, "400"
	rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": []any{changed}})
	if _, out = web.do("GET", "/api/todos?status=open", nil, true); len(out["todos"].([]any)) != 0 {
		t.Fatalf("todo selesai tidak boleh dibuka lagi: %v", out)
	}

	// Todo dihapus pengguna → tidak diimpor ulang.
	web.do("DELETE", "/api/todos/"+itoa(todoID), nil, true)
	changed["updated_at"] = "500"
	res, _, _ = rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": []any{changed}})
	if res["results"].([]any)[0].(map[string]any)["action"] != "skipped" {
		t.Fatalf("todo terhapus: %v", res)
	}

	// Item tidak valid tidak menggagalkan item lain; url wajib https.
	res, isErr, text = rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": []any{
		map[string]any{"external_id": "2001", "title": "Bahaya", "url": "javascript:alert(1)"},
		map[string]any{"external_id": "2002", "title": "Aman"},
	}})
	if isErr || res["summary"].(map[string]any)["error"] != 1.0 || res["summary"].(map[string]any)["created"] != 1.0 {
		t.Fatalf("item tidak valid: %s", text)
	}
	if _, isErr, _ := rw.call("sync_external_todos", map[string]any{"provider": "jira", "items": items}); !isErr {
		t.Fatal("provider asing harus ditolak")
	}

	// Isolasi pengguna: siti tidak melihat todo/link budi.
	siti := login(t, h, "siti")
	if _, out = siti.do("GET", "/api/todos", nil, true); len(out["todos"].([]any)) != 0 {
		t.Fatalf("todo budi bocor: %v", out)
	}
}

// Sinkron otomatis dari aplikasi Mac: output mentah meegle-cli → todo.
func TestMeegleSyncEndpoint(t *testing.T) {
	s, h := newTestServer(t)
	mkUser(t, s, "budi")
	web := login(t, h, "budi")
	page := map[string]any{"list": []any{
		map[string]any{"work_item_info": map[string]any{"work_item_id": 501, "work_item_name": "Review PR", "work_item_type_key": "story",
			"project_simple_name": "web"}, "updated_at": 1},
	}}
	body := map[string]any{"host": "meegle.com", "todo": []any{page}}
	if code, _ := web.do("POST", "/api/integrations/meegle/sync", body, true); code != 400 {
		t.Fatalf("belum diaktifkan harus 400, dapat %d", code)
	}
	web.do("PUT", "/api/me/prefs", map[string]any{"meegle": true}, true)
	code, out := web.do("POST", "/api/integrations/meegle/sync", body, true)
	if code != 200 || out["summary"] != "1 baru" {
		t.Fatalf("sinkron: %d %v", code, out)
	}
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	td := out["todos"].([]any)[0].(map[string]any)
	ext := td["external"].([]any)[0].(map[string]any)
	if td["title"] != "Review PR" || ext["url"] != "https://meegle.com/web/story/detail/501" || ext["key"] != "#501" {
		t.Fatalf("todo: %v", td)
	}
	// Status terakhir terlihat di prefs.
	_, out = web.do("GET", "/api/me", nil, true)
	if p := out["prefs"].(map[string]any); p["meegleLastSummary"] != "1 baru" || p["meegleLastSync"] == "" {
		t.Fatalf("prefs: %v", p)
	}
	// Sinkron lagi tanpa perubahan di Meegle (updated_at sama) → todo tidak disentuh.
	if _, out = web.do("POST", "/api/integrations/meegle/sync", body, true); out["summary"] != "tidak ada perubahan" {
		t.Fatalf("tanpa perubahan: %v", out)
	}
	// Selesai di Meegle (muncul di halaman done, updated_at baru) → todo selesai.
	page["list"].([]any)[0].(map[string]any)["updated_at"] = 2
	body = map[string]any{"host": "meegle.com", "done": []any{page}}
	if _, out = web.do("POST", "/api/integrations/meegle/sync", body, true); out["summary"] != "1 selesai" {
		t.Fatalf("selesai: %v", out)
	}
	// Item dengan beberapa node: satu node selesai (halaman done) tapi node lain masih di halaman todo →
	// todo tetap terbuka (dulu halaman done menimpa todo dan item pindah ke Selesai).
	multi := func(state, key string) map[string]any {
		return map[string]any{"list": []any{map[string]any{"node_info": map[string]any{"node_name": state, "node_state_key": key},
			"work_item_info": map[string]any{"work_item_id": 503, "work_item_name": "Instant settlement"}}}}
	}
	if code, out := web.do("POST", "/api/integrations/meegle/sync", map[string]any{"host": "meegle.com",
		"todo": []any{multi("Tech Design", "state_3")}, "done": []any{multi("PRD Review", "state_2")}}, true); code != 200 || out["summary"] != "1 baru" {
		t.Fatalf("item todo + done: %d %v", code, out)
	}
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	if td := out["todos"].([]any)[0].(map[string]any); td["title"] != "[Tech Design] Instant settlement" {
		t.Fatalf("item yang masih di halaman todo harus tetap terbuka: %v", out["todos"])
	}
	// Detail `workitem get` melengkapi prioritas, node owner & tautan.
	page2 := map[string]any{"list": []any{map[string]any{"node_info": map[string]any{"node_name": "Backend Development",
		"node_state_key": "node_be_dev_502"}, "work_item_info": map[string]any{"work_item_id": 502, "work_item_name": "Voucher"}}}}
	detail := map[string]any{"work_item_attribute": map[string]any{"work_item_id": "502", "owned_project": map[string]any{"simple_name": "app"},
		"work_item_type": map[string]any{"key": "story"}, "create_time": "2026-05-13T06:40:37Z"},
		"work_item_current_node": []any{map[string]any{"id": "be_dev", "name": "Backend Development",
			"owners": []any{map[string]any{"name": "Kiki", "key": "7641926886729338394"}}}},
		"work_item_fields": []any{map[string]any{"key": "priority", "value": map[string]any{"label": "P1"}}}}
	if code, out := web.do("POST", "/api/integrations/meegle/sync", map[string]any{"host": "meegle.com", "todo": []any{page2},
		"details": []any{detail}}, true); code != 200 || out["summary"] != "1 baru" {
		t.Fatalf("sinkron dengan detail: %d %v", code, out)
	}
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	td = out["todos"].([]any)[0].(map[string]any)
	if td["title"] != "[p1][Backend Development][Kiki] Voucher" || td["priority"] != "high" ||
		td["external"].([]any)[0].(map[string]any)["url"] != "https://meegle.com/app/story/detail/502?activeStateId=be_dev" {
		t.Fatalf("todo dengan detail: %v", td)
	}
	// Format judul bawaan terlihat di prefs; diubah → judul todo Meegle langsung disusun ulang tanpa sinkron.
	_, out = web.do("GET", "/api/me", nil, true)
	if parts := out["prefs"].(map[string]any)["meegleTitle"].(map[string]any)["parts"].([]any); len(parts) != 6 ||
		parts[0].(map[string]any)["part"] != "priority" || parts[0].(map[string]any)["show"] != true || parts[3].(map[string]any)["show"] != false {
		t.Fatalf("format bawaan: %v", parts)
	}
	if code, _ := web.do("PUT", "/api/me/prefs", map[string]any{"meegleTitle": map[string]any{"owner": "nickname"}}, true); code != 400 {
		t.Fatalf("owner tidak dikenal harus 400, dapat %d", code)
	}
	format := map[string]any{"owner": "first", "parts": []any{
		map[string]any{"part": "state", "show": true}, map[string]any{"part": "id", "show": true},
		map[string]any{"part": "priority", "show": true}, map[string]any{"part": "owner", "show": false}, map[string]any{"part": "bogus", "show": true}}}
	if code, out := web.do("PUT", "/api/me/prefs", map[string]any{"meegleTitle": format}, true); code != 200 ||
		len(out["prefs"].(map[string]any)["meegleTitle"].(map[string]any)["parts"].([]any)) != 6 {
		t.Fatalf("simpan format: %d %v", code, out)
	}
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	if title := out["todos"].([]any)[0].(map[string]any)["title"]; title != "[Backend Development][#502][p1] Voucher" {
		t.Fatalf("judul disusun ulang: %v", title)
	}
	// Sinkron berikutnya memakai format itu; owner "saya sendiri" (dari `user me`) disembunyikan.
	format["parts"].([]any)[3].(map[string]any)["show"] = true
	format["hideSelf"] = true
	web.do("PUT", "/api/me/prefs", map[string]any{"meegleTitle": format}, true)
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	if title := out["todos"].([]any)[0].(map[string]any)["title"]; title != "[Backend Development][#502][p1][Kiki] Voucher" {
		t.Fatalf("owner nama depan: %v", title)
	}
	me := map[string]any{"name": "Kiki Raihan", "user_key": "7641926886729338394", "email": "kiki@example.com"}
	web.do("POST", "/api/integrations/meegle/sync", map[string]any{"host": "meegle.com", "todo": []any{page2},
		"details": []any{detail}, "me": me}, true)
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	if title := out["todos"].([]any)[0].(map[string]any)["title"]; title != "[Backend Development][#502][p1] Voucher" {
		t.Fatalf("owner saya sendiri disembunyikan: %v", title)
	}
	// Owner nama belakang / inisial.
	format["hideSelf"] = false
	format["owner"] = "initials"
	web.do("PUT", "/api/me/prefs", map[string]any{"meegleTitle": format}, true)
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	if title := out["todos"].([]any)[0].(map[string]any)["title"]; title != "[Backend Development][#502][p1][K] Voucher" {
		t.Fatalf("owner inisial: %v", title)
	}
	web.do("PUT", "/api/me/prefs", map[string]any{"meegleTitle": map[string]any{"parts": []any{}}}, true) // kosong = bawaan
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	if title := out["todos"].([]any)[0].(map[string]any)["title"]; title != "[p1][Backend Development][Kiki] Voucher" {
		t.Fatalf("kembali ke bawaan: %v", title)
	}

	// Detail gagal diambil di sinkron berikutnya → tautan tiket tetap ada (judul & state tetap mengikuti mywork).
	web.do("POST", "/api/integrations/meegle/sync", map[string]any{"host": "meegle.com", "todo": []any{page2}}, true)
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	td = out["todos"].([]any)[0].(map[string]any)
	link := "https://meegle.com/app/story/detail/502?activeStateId=be_dev"
	if td["external"].([]any)[0].(map[string]any)["url"] != link ||
		!strings.HasPrefix(td["notes"].(string), "----- sync from meegle -----\n"+link+"\nstate: Backend Development") {
		t.Fatalf("tautan harus tetap ada: %v", td)
	}
	// Blok info: tanggal dibuat & lama berjalan tampil bawaan; format blok info diubah → detail langsung disusun ulang,
	// catatan pengguna di luar blok tetap.
	if !strings.Contains(td["notes"].(string), "\ncreated: 2026-05-13\non going: ") {
		t.Fatalf("created/on going: %q", td["notes"])
	}
	id := td["id"]
	web.do("PUT", fmt.Sprintf("/api/todos/%v", id), map[string]any{"notes": "catatanku\n\n" + td["notes"].(string)}, true)
	info := map[string]any{"parts": []any{map[string]any{"part": "ongoing", "show": false}, map[string]any{"part": "created", "show": false},
		map[string]any{"part": "state", "show": true}, map[string]any{"part": "link", "show": true}}}
	if code, out := web.do("PUT", "/api/me/prefs", map[string]any{"meegleInfo": info}, true); code != 200 ||
		len(out["prefs"].(map[string]any)["meegleInfo"].(map[string]any)["parts"].([]any)) != 7 {
		t.Fatalf("simpan format info: %d %v", code, out)
	}
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	td = out["todos"].([]any)[0].(map[string]any)
	if want := "catatanku\n\n----- sync from meegle -----\nstate: Backend Development\n" + link + "\n----- end sync -----"; td["notes"] != want {
		t.Fatalf("info disusun ulang:\n%q\nmau\n%q", td["notes"], want)
	}
	// Minta sinkron dari perangkat lain (Android) → tercatat di prefs untuk aplikasi Mac.
	if code, out := web.do("POST", "/api/integrations/meegle/request-sync", nil, true); code != 200 || out["requested"] != true {
		t.Fatalf("minta sinkron: %d %v", code, out)
	}
	if _, out = web.do("GET", "/api/me", nil, true); out["prefs"].(map[string]any)["meegleSyncRequest"] == "" {
		t.Fatalf("meegleSyncRequest kosong: %v", out["prefs"])
	}
	// Format asing → 422 dengan nama field saja.
	code, out = web.do("POST", "/api/integrations/meegle/sync", map[string]any{"todo": []any{map[string]any{"list": []any{map[string]any{"x": 1}}}}}, true)
	if code != 422 || out["keys"] == nil {
		t.Fatalf("format asing: %d %v", code, out)
	}
	// Host tidak valid ditolak.
	if code, _ := web.do("POST", "/api/integrations/meegle/sync", map[string]any{"host": "https://x", "todo": []any{page}}, true); code != 400 {
		t.Fatalf("host tidak valid: %d", code)
	}
}
