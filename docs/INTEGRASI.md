# Integrasi — impor work item Meegle jadi todo

AI Todo bisa mengimpor **work item Meegle (Lark Project)** yang ditugaskan kepadamu menjadi todo, **satu arah**
(Meegle → AI Todo), dengan **login session** akun Meegle-mu lewat [`meegle-cli`](https://github.com/larksuite/meegle-cli)
— tanpa API key / plugin. Dua jalan, aturan datanya sama:

```
A. Otomatis   Meegle ──(meegle-cli di Mac)──▶ aplikasi Mac AI Todo ──(POST /api/integrations/meegle/sync)──▶ server
B. Lewat AI   Meegle ──(meegle-cli)──▶ Claude Code / AI lain ──(MCP: sync_external_todos)──▶ server
```

Server AI Todo **tidak pernah memegang login / token Meegle** — sesi Meegle tersimpan di komputer tempat CLI berjalan.

## A. Otomatis dari aplikasi Mac (disarankan)

1. Pasang **meegle-cli** di Mac lalu login (browser):

   ```bash
   npx @lark-project/meegle@latest install
   ```

2. Nyalakan **Impor dari Meegle**: Mac → Pengaturan → Umum (atau web → Pengaturan → Integrasi Meegle).

Selesai. Aplikasi Mac menjalankan `meegle mywork todo` (semua halaman *todo* + halaman pertama *done*) **saat terhubung /
dibuka, tiap 15 menit, dan saat ↻ / ⌘R / tombol Sinkronkan** — juga saat ↻ di tab Todo Android / "Sinkronkan sekarang" di
web ditekan (keduanya hanya *meminta*; yang menjalankan tetap aplikasi Mac yang sedang menyala; ↻ yang ikut sinkron Meegle bisa
dimatikan: Mac → Pengaturan → Umum / Android → Pengaturan → Integrasi Meegle "↻ sekalian sinkron Meegle"), ditambah `meegle workitem get` per item (prioritas, node owner,
tautan), lalu mengirim output mentahnya ke server. Status terakhir
tampil di Pengaturan (Mac & web): mis. "Terakhir hari ini 10.32 · 2 baru". Galat yang mungkin: meegle-cli belum terpasang /
belum login (`meegle auth login`) / Meegle tidak bisa dihubungi (dicoba lagi 15 menit kemudian). Hanya berjalan selama Mac
menyala; hasilnya terlihat di web & Android juga.

`meegle` dicari lewat shell login (`zsh -lc`), jadi lokasi Homebrew / nvm / npm global sama dengan di Terminal.

## B. Lewat AI (MCP)

Untuk komputer tanpa aplikasi Mac.

1. **Aktifkan** integrasi seperti di atas (selama mati, tool impor menolak).
2. **Sambungkan MCP AI Todo** ke Claude Code dengan token **baca & tulis** (lihat [MCP.md](MCP.md)):

   ```bash
   claude mcp add --transport http aitodo https://DOMAIN/mcp --header "Authorization: Bearer ait_…"
   ```

3. **Pasang meegle-cli + skill-nya**, lalu login (browser; di mesin tanpa layar pakai device code yang dipandu CLI):

   ```bash
   npx @lark-project/meegle@latest install
   ```

4. Minta AI-mu, misalnya (contoh ini juga ada di Pengaturan, tinggal salin):

> Ambil work item Meegle yang ditugaskan ke saya dan belum selesai (pakai meegle CLI), lalu impor ke AI Todo dengan
> tool sync_external_todos (provider meegle: external_id, key, url, judul, tenggat, updated_at, done).

Bisa diulang kapan saja (mis. tiap pagi) — impor **idempoten**: item yang sama tidak menjadi todo ganda.

## Aturan data

| Hal | Perilaku |
|---|---|
| Item baru | jadi todo, `source = meegle`, kategori bawaan **Meegle** (bisa diganti lewat `list`) |
| Judul | **milik Meegle**: `[priority][state][node owner] nama`, mis. `[p0][development][kiki] payment link feature` (prioritas huruf kecil; bagian yang kosong dilewati) — selalu disamakan tiap sinkron (state / owner berubah → judul ikut berubah; ubahan judul di AI Todo kembali ke versi Meegle) |
| Tenggat | **milik Meegle**, disamakan tiap sinkron |
| Detail **di antara** `----- sync from meegle -----` dan `----- end sync -----` | **milik Meegle**, ditulis ulang tiap sinkron: tautan item (dengan `?activeStateId=`), `priority: …`, `state: …`, `node owner: …`, `due: …` (kalau ada), `created: …`, `on going: …` (lama sejak dibuat) — baris & urutannya bisa diatur; ubahan di bagian ini akan tertimpa |
| Detail **di atas & di bawah** blok itu, kategori, prioritas | **milikmu** (tidak pernah ditimpa); prioritas & kategori hanya diisi saat todo dibuat |
| Jam tenggat, pengingat | milikmu; notifikasi tenggat, pengingat, ringkasan WhatsApp berjalan seperti todo biasa |
| Selesai di Meegle | todo diselesaikan (pengingat sekali-jalan miliknya ikut mati) |
| Node-mu ada yang selesai, tapi masih ada node-mu yang belum (item muncul di halaman *todo* & *done*) | todo **tetap terbuka** — hanya item yang muncul di *done* saja yang dianggap selesai |
| Dibuka lagi di Meegle | todo **tidak** dibuka lagi — selesai di AI Todo tetap selesai |
| Item sudah selesai saat impor pertama | dilewati |
| Todo kamu hapus | item itu tidak diimpor lagi (undo hapus → link-nya hidup lagi) |
| Selesai / ubah di AI Todo | **tidak** dikirim ke Meegle (satu arah) |

**Format judul bisa diatur** (web → Pengaturan → Integrasi Meegle, Mac → Pengaturan → Umum → Format judul Meegle, Android →
Pengaturan → Integrasi Meegle; berlaku untuk semua perangkat): centang bagian yang tampil — prioritas, state / node, node owner,
ID tiket (`#23487115`), jenis (`Features`), proyek — dan seret untuk mengubah urutan; nama owner lengkap / nama depan /
nama belakang / inisial (Mohammad Zulkifli Katili → `MZK`);
"sembunyikan owner kalau itu saya" (dikenali dari `meegle user me` saat sinkron Mac). Judul todo Meegle yang sudah ada langsung
disusun ulang.

**Info di detail juga bisa diatur** (web & Android: di bawah format judul, Mac → Pengaturan → Umum → Info di detail Meegle):
centang & urutkan baris tautan, prioritas, state, node owner, tenggat, tanggal dibuat, lama berjalan. Detail todo Meegle yang
sudah ada langsung disusun ulang (hanya isi blok; catatanmu di luar blok tidak disentuh). "Lama berjalan" dihitung dari tanggal
dibuat sampai sinkron terakhir (diperbarui tiap sinkron).

Contoh detail todo:

```
(catatanmu di atas — bebas diubah, tidak pernah ditimpa)

----- sync from meegle -----
https://project.larksuite.com/spd/story/detail/24368313?activeStateId=state_2
priority: p0
state: technical design
node owner: bryant
due: 2026-06-01
created: 2026-05-13
on going: 1 bulan 2 hari
----- end sync -----

(catatanmu di bawah — juga aman)
```

Hanya isi di antara kedua garis yang diganti tiap sinkron; teks di atas & di bawahnya tidak disentuh. Tiap garis harus satu baris
utuh. **Kalau salah satu garis terhapus / rusak, tidak ada yang dihapus**: blok baru ditambahkan utuh di bagian bawah, sisa blok
lama tetap ada (hapus sendiri kalau mau) — lebih baik dobel daripada catatanmu hilang. Todo lama (blok info di awal detail, sebelum
0.34) otomatis dipindah ke format ini pada sinkron berikutnya: blok lama dibuang dari awal, sisanya jadi catatanmu di atas blok.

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
- Sinkron dari Mac: `POST /api/integrations/meegle/sync` `{host, todo: [halaman…], done: [halaman…], details: [workitem get…]}` — halaman = output
  JSON mentah `meegle mywork todo --format json` (maks. 20 halaman masing-masing, body maks. 4 MB, 30×/jam). Dibaca
  `internal/meegle` secara toleran (beberapa nama field dicoba: `work_item_info.work_item_id/work_item_name/
  work_item_type_key/project_simple_name`, tenggat `end_time`/`plan_end_time`/…, stempel ms/detik atau `YYYY-MM-DD`;
  state/node dari `node_info` / `current_node(s)` / `state_info` / `nodes` (`node_name`/`state_name`/`name`, key
  `node_key`/`state_key`/…), node owner dari `node_owners`/`owners`/… (teks atau objek `name_en`/`name`/…; `user_key`
  angka diabaikan). Output asli `mywork todo` berisi satu baris per node / sub-tugas (`node_info.node_name`,
  `node_info.node_state_key`, `state_info.start_state_key_name`, `project_key`) tanpa prioritas, owner, maupun `simple_name`:
  baris dengan `work_item_id` sama digabung jadi satu todo (state disambung koma). Karena itu aplikasi Mac juga menjalankan
  `meegle workitem get --work-item-id ID --project-key KEY --fields '["priority"]' --format json` per item (maks. 50 per sinkron)
  dan mengirim output mentahnya di `details` (maks. 100); `meegle.ParseDetail` membaca prioritas
  (`work_item_fields[key=priority].value.label`), node owner (`work_item_current_node[].owners[].name` untuk node baris itu,
  lalu semua node berjalan, lalu `current_status_operator`) dan `owned_project.simple_name` + `work_item_type.key` untuk tautan.
  Judul & blok info disusun `meegle.Title` / `meegle.Info`; blok info ditulis di antara
  `----- sync from meegle -----` (`core.syncMarker`) dan `----- end sync -----` (`core.SyncEndMarker`); `core.withInfo` hanya
  mengganti isi pasangan utuh terakhir, tanpa pasangan utuh blok baru ditambahkan di bawah (tidak menghapus apa pun);
  `external_links.info_block` dipakai untuk memindahkan todo format lama.
  Tautan `https://{host}/{simple_name}/{type}/detail/{id}` hanya kalau semuanya ada (host dari `meegle auth status`);
  kalau detail sebuah item gagal diambil, tautan yang sudah tersimpan tetap dipakai. Format asing → 422 berisi **nama field
  saja** (juga di log) supaya pembacanya bisa diperbaiki cukup dengan deploy server. Hasil terakhir di prefs
  `meegleLastSync` / `meegleLastSummary` (hanya baca).
- Format judul: pref `meegleTitle` (`core.TitleFormat`, `PUT /api/me/prefs`), disusun `core.RenderTitle` dari
  `external_links.parts` (JSON `core.ExternalParts`: nama, prioritas, state, owner {name, key}, id, jenis, proyek — tanpa email);
  format berubah → `core.RerenderExternal` (judul + blok info). "Saya" = `meegle user me` (body sinkron `me`, setting `meegle_self`).
  Nama owner: `core.OwnerName` (`full` / `first` / `last` / `initials`).
- Blok info: pref `meegleInfo` (`core.InfoFormat`: link, priority, state, owner, due, created, ongoing), disusun `core.RenderInfo`
  dari `external_links.parts` (+ `url`, `due`, `created` — `work_item_attribute.create_time`; kalau detail gagal diambil, tanggal
  dibuat yang tersimpan tetap dipakai). Lama berjalan: `core.Elapsed` (hari kalender di zona pengguna).
- Minta sinkron dari perangkat tanpa meegle-cli: `POST /api/integrations/meegle/request-sync` (30×/jam) menyimpan waktu di setting
  `meegle_sync_request` (pref `meegleSyncRequest`, hanya baca) + membangunkan long-poll; aplikasi Mac yang melihat nilai baru
  menjalankan `syncMeegle(force: true)`. Server tetap tidak menjalankan meegle-cli.
- Mac: `MeegleCLI` (Client.swift, hanya Foundation) menjalankan CLI, `Store.syncMeegle` mengatur jadwal.
- Tes: `internal/meegle/parse_test.go`, `internal/httpapi/external_test.go`, Swift ClientCheck (meegle-cli palsu).
- Rencana berikutnya (belum): impor di server tanpa Mac (OpenAPI Meegle + plugin), sinkron status dua arah, Lark Tasks.
