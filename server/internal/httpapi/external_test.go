package httpapi

import (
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

	// Pengguna mengubah detail & prioritas; impor ulang tanpa perubahan tidak menyentuh apa pun.
	web.do("PUT", "/api/todos/"+itoa(todoID), map[string]any{"notes": "catatanku", "priority": "low", "title": "Judul lokal"}, true)
	res, _, _ = rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": items[:1]})
	if res["results"].([]any)[0].(map[string]any)["action"] != "unchanged" {
		t.Fatalf("tidak berubah: %v", res)
	}

	// Berubah di Meegle: judul & tenggat ikut, detail & prioritas tetap milik pengguna.
	changed := map[string]any{"external_id": "1001", "title": "Halaman login v2", "due_date": "2026-12-09", "notes": "x",
		"priority": "high", "updated_at": "200"}
	res, _, _ = rw.call("sync_external_todos", map[string]any{"provider": "meegle", "items": []any{changed}})
	if res["results"].([]any)[0].(map[string]any)["action"] != "updated" {
		t.Fatalf("diperbarui: %v", res)
	}
	_, out = web.do("GET", "/api/todos?status=open", nil, true)
	td = out["todos"].([]any)[0].(map[string]any)
	if td["title"] != "Halaman login v2" || td["dueDate"] != "2026-12-09" || td["notes"] != "catatanku" || td["priority"] != "low" {
		t.Fatalf("pemilik field: %v", td)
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
