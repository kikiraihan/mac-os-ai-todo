# Integrasi — impor work item Meegle jadi todo

AI Todo bisa mengimpor **work item Meegle (Lark Project)** yang ditugaskan kepadamu menjadi todo, **satu arah**
(Meegle → AI Todo). Yang membaca Meegle adalah **AI-mu sendiri** (mis. Claude Code dengan
[`meegle-cli`](https://github.com/larksuite/meegle-cli), login akun Meegle-mu), lalu mengirim hasilnya ke AI Todo lewat
[MCP](MCP.md) (tool `sync_external_todos`).

```
Meegle ──(meegle-cli, login akunmu)──▶ Claude Code / AI lain ──(MCP: sync_external_todos)──▶ AI Todo
```

Server AI Todo **tidak pernah memegang login / token Meegle** — sesi Meegle tersimpan di komputer tempat CLI berjalan.

## Menyiapkan (sekali)

1. **Aktifkan** di AI Todo: web → Pengaturan → **Integrasi Meegle** → centang *Izinkan AI mengimpor dari Meegle*
   (atau Mac: Pengaturan → Umum → *Impor dari Meegle*). Selama mati, tool impor menolak.
2. **Sambungkan MCP AI Todo** ke Claude Code dengan token **baca & tulis** (lihat [MCP.md](MCP.md)):

   ```bash
   claude mcp add --transport http aitodo https://DOMAIN/mcp --header "Authorization: Bearer ait_…"
   ```

3. **Pasang meegle-cli + skill-nya**, lalu login (browser; di mesin tanpa layar pakai device code yang dipandu CLI):

   ```bash
   npx @lark-project/meegle@latest install
   ```

## Memakai

Minta AI-mu, misalnya (contoh ini juga ada di Pengaturan, tinggal salin):

> Ambil work item Meegle yang ditugaskan ke saya dan belum selesai (pakai meegle CLI), lalu impor ke AI Todo dengan
> tool sync_external_todos (provider meegle: external_id, key, url, judul, tenggat, updated_at, done).

Bisa diulang kapan saja (mis. tiap pagi) — impor **idempoten**: item yang sama tidak menjadi todo ganda.

## Aturan data

| Hal | Perilaku |
|---|---|
| Item baru | jadi todo, `source = meegle`, kategori bawaan **Meegle** (bisa diganti lewat `list`) |
| Judul & tenggat | **milik Meegle**: diperbarui saat item berubah di sana (`updated_at` berbeda dari impor sebelumnya) |
| Detail, kategori, prioritas | hanya diisi saat todo dibuat; sesudahnya **milikmu** (tidak ditimpa) |
| Jam tenggat, pengingat | milikmu; notifikasi tenggat, pengingat, ringkasan WhatsApp berjalan seperti todo biasa |
| Selesai di Meegle | todo diselesaikan (pengingat sekali-jalan miliknya ikut mati) |
| Dibuka lagi di Meegle | todo **tidak** dibuka lagi — selesai di AI Todo tetap selesai |
| Item sudah selesai saat impor pertama | dilewati |
| Todo kamu hapus | item itu tidak diimpor lagi (undo hapus → link-nya hidup lagi) |
| Selesai / ubah di AI Todo | **tidak** dikirim ke Meegle (satu arah) |

Todo hasil impor menampilkan label **Meegle KEY** — web: klik label (membuka item di Meegle), lembar ubah: *Buka di
Meegle*; Mac: klik kanan baris → *Buka di Meegle*. Hanya tautan `https` yang diterima.

## Untuk pengembang

- Tabel `external_links` (`internal/db`): `user_id`, `todo_id`, `provider`, `external_id` (unik per pengguna & provider),
  `external_key`, `url`, `remote_updated_at`. Sengaja tanpa FK ke `todos` (supaya undo hapus mengembalikan link).
  Tabel `todos` tidak berubah; `GET /api/todos` menambahkan `external: [{provider, key, url}]` per todo.
- Logika di `core.UpsertExternalTodo` (`internal/core/external.go`) — semua tulis lewat `CreateTodo` / `UpdateTodo` /
  `CompleteTodo` (validasi sama dengan form). Provider yang diizinkan: `core.ExternalProviders` (saat ini `meegle`).
- Tool MCP `sync_external_todos` (scope tulis, maks. 100 item per panggilan, satu transaksi; item tidak valid dilaporkan
  `error` tanpa menggagalkan yang lain). Ditolak kalau setting pengguna `integration_meegle` ≠ `1`
  (`PUT /api/me/prefs {"meegle": true}`).
- Tes: `internal/httpapi/external_test.go`.
- Rencana berikutnya (belum): impor otomatis di server (penjadwal + OpenAPI Meegle), sinkron status dua arah, Lark Tasks.
