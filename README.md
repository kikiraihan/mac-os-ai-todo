# AI Todo

Todo list & pengingat yang bisa dikelola **lewat chat dengan AI** maupun **secara manual**.
Ketik *"besok jam 9 ingetin telpon bengkel"* dan asisten membuat todo beserta pengingatnya;
notifikasi muncul di HP (PWA) dan nanti juga di menu bar Mac. Asisten mengingat kebiasaan dan
konteksmu antar percakapan (konsep ingatan dari Hermes Agent).

- **Server**: Go + SQLite, satu binary (PWA ikut tertanam)
- **Web/PWA**: Vue 3 + Vite, bisa di-install di HP, tablet, PC
- **AI gratis**: kenari (`:free`), Agnes AI, OpenRouter (`:free`, mis. Qwen) — dengan fallback
- **Mac**: aplikasi menu bar — todo hari ini + badge, centang cepat, chat asisten (⌥⌘T), notifikasi lokal

Rancangan lengkap: [`docs/PRD.md`](docs/PRD.md). Tahapan kerja: [`_todo/00-tracker.md`](_todo/00-tracker.md).

![AI Todo: PWA di browser dan aplikasi menu bar Mac](docs/screenshots/overview.webp)

## Fitur

| Menu | Isi |
|---|---|
| **Asisten** | chat: tambah/ubah/selesai/hapus todo & pengingat, tanya jadwal, simpan ingatan. Aksi tampil sebagai kartu dengan tombol **↶ Batalkan**; hapus & perubahan massal minta konfirmasi. Tanpa AI: `/todo`, `/selesai <no>`, `/hari-ini`, `/undo`, `/bantuan` |
| **Todo** | tambah cepat, form lengkap (tenggat, jam, daftar, prioritas, catatan, buat pengingat), centang, tab Hari ini / Akan datang / Tanpa tenggat / Selesai, cari, filter |
| **Pengingat** | sekali, harian, mingguan, bulanan, tahunan, tiap N menit/jam dalam rentang jam; berakhir pada tanggal / setelah N kali; tunda, jeda |
| **Ingatan AI** | profil & catatan yang selalu dibawa asisten; lihat/ubah/hapus, ekspor `.md` |
| **Pengaturan** | notifikasi perangkat ini, ringkasan pagi & dorongan terlambat, **WhatsApp** (nomor tujuan, pesan rutin pagi & malam, pengingat — butuh WAHA di server), profil & zona waktu, password, perangkat & token aplikasi Mac |
| **Admin** (akun admin terpisah, `/admin`) | akun admin, ringkasan, pengguna, **katalog Model AI** (tes, aktif/nonaktif, urutan fallback, tambah manual / dari daftar API provider), persona & batas asisten, **WhatsApp** (koneksi WAHA, session pengirim + scan QR, akses pengguna, kirim tes, log pesan tanpa isi), **AI Call Log** (request keluar ke provider AI) & **System Log** (error server) |

## Tangkapan layar

| Asisten (chat) | Di HP: asisten, todo, pengingat |
|---|---|
| ![Chat asisten dengan kartu aksi dan tombol Batalkan](docs/screenshots/web-chat.webp) | ![PWA di HP](docs/screenshots/web-phone.webp) |

Semua tangkapan layar (termasuk mode gelap, Pengingat, Ingatan AI) ada di [`docs/screenshots/`](docs/screenshots/).
Gambar aplikasi Mac (`mac-*.webp`, juga sisi kanan gambar di atas) adalah **ilustrasi** berdasarkan tata letak
AppKit di `main.swift`, bukan tangkapan layar asli — ganti dengan yang asli kalau sudah ada.

## Aplikasi menu bar Mac

Unduh `AITodo.zip` dari [Releases](https://github.com/kikiraihan/mac-os-ai-todo/releases/latest)
(atau artefak build GitHub Actions), ekstrak, pindahkan `AITodo.app` ke **Applications**, lalu sekali saja:

```bash
xattr -cr /Applications/AITodo.app
```

Setelah terhubung ke server, pembaruan berikutnya dicek & diunduh **lewat server AI Todo** (repo boleh
private; server butuh `GITHUB_RELEASE_TOKEN` di `.env`, lihat DEPLOY.md §4). File rilis tetap dicek
tanda tangan Ed25519-nya di Mac sebelum dipasang.

```bash
open /Applications/AITodo.app
```

Klik ikon ✓ di menu bar → **Hubungkan ke server…** → alamat server, username, password. Password
tidak disimpan; Mac mendapat **token perangkat** sendiri di Keychain (bisa dicabut dari web →
Pengaturan → Perangkat). Alternatif: **Pakai token…** dengan token dari halaman Pengaturan web.

| Di menu bar | Fungsi |
|---|---|
| ✓ + angka | jumlah todo hari ini + terlambat (bisa disembunyikan) |
| klik ikon (atau ⇧⌥⌘T dari mana saja; ⌥⌘T = langsung tab Chat) | popover; tombol 🌐 = buka di browser, ⚙︎ = jendela Pengaturan; ⌘1 / ⌘2 / ⌘3 atau ⌃⇥ / ⌃⇧⇥ = pindah tab |
| tab **Chat** | gaya Claude: pesanmu di gelembung kanan, jawaban asisten penuh lebar di bawahnya; ↩ kirim, ⇧↩ baris baru; tombol **Ya, lakukan / Batal / Batalkan aksi terakhir** untuk kartu aksi |
| tab **Manual** | tambah todo lewat tombol ＋ di header / ⌘N (judul, tenggat hari ini/besok/lusa, jam; Esc menutup); filter **Hari ini** (terlambat, hari ini, 3 pengingat berikutnya) / **Semua** (semua todo terbuka per tanggal + tanpa tenggat; klik kanan filter atau Pengaturan → Umum untuk mengelompokkan per **kategori**) — klik lingkaran = tandai selesai; **ubah todo**: tahan ⌥ lalu klik ✎, klik dua kali judul, atau klik kanan → Ubah… (judul, kategori, prioritas, tanggal & jam lewat picker) |
| klik kanan ikon | menu singkat: buka asisten, tambah todo, kelola semua todo…, Pengaturan…, cek pembaruan, Keluar |
| Pengaturan (⚙︎) | jendela sendiri: **Umum** (badge, kelompok todo & kelompok bisa dilipat, notifikasi, buka saat login), **Pintasan** (semua pintasan papan ketik bisa diubah / dimatikan, ada Kembalikan bawaan), **Todo** (kelola lengkap seperti web: filter, cari, kategori, tambah, ubah, selesai/buka lagi, hapus, arsipkan), **WhatsApp** (nomor tujuan, pesan rutin pagi & malam, pengingat, Kirim tes — kalau aktif di server), **Akun** (server, putuskan), **Ingatan**, **Tentang** (pembaruan, keluar) |
| Notifikasi | pengingat & tenggat (10 menit sebelum) sebagai notifikasi Mac, tombol **Selesai** / **Tunda 10 mnt** |

Build sendiri (butuh Xcode Command Line Tools): `./scripts/build.sh` → `build/AITodo.app`.
Klien HTTP-nya (`Sources/AITodo/Client.swift`) bisa diuji di Linux/macOS terhadap server asli:
`./scripts/test-client.sh`.

> Kalau di Mac yang sama kamu juga menyalakan notifikasi PWA di browser, notifikasi bisa muncul dua
> kali — pilih salah satu.

## Menjalankan lokal

```bash
# terminal 1 — server (http://127.0.0.1:8080)
cd server && DATA_DIR=../data SECURE_COOKIES=false ADMIN_PASSWORD='password-panjang-sekali' \
  KENARI_API_KEY=kn-... go run ./cmd/server

# terminal 2 — web dev (http://localhost:5173, /api diproksikan ke :8080)
cd web && npm install && npm run dev
```

Tanpa `ADMIN_PASSWORD`, password admin acak dibuat dan dicetak **sekali** di log. Akun admin
terpisah dari akun pengguna: masuk di `/admin`, lalu buat akun pengguna untuk memakai todo
(Admin → Pengguna). Admin lain dibuat di Admin → Akun admin atau `aitodo admin <username>`. Isi minimal satu
`*_API_KEY` supaya asisten AI bisa menjawab; tanpa key, semua fitur manual tetap jalan.

`make build` menghasilkan satu binary `build/aitodo` dengan PWA di dalamnya. `make ci` menjalankan
cek yang sama dengan GitHub Actions.

## Deploy (Docker, di belakang reverse proxy)

```bash
cp .env.example .env && nano .env   # password admin acak, API key, APP_PORT, PUBLIC_URL
make up                             # build image & jalankan di 127.0.0.1:APP_PORT
make backup                         # salin database (aman saat berjalan) ke ./backups/
```

Arahkan subdomain (mis. `todo.katili.dev`) dari nginx/Caddy host ke `127.0.0.1:APP_PORT` dengan
HTTPS dan header `X-Real-IP`. Web Push dan install PWA di iPhone butuh HTTPS.

Panduan langkah demi langkah (bisa langsung diberikan ke agen AI di server): **[`DEPLOY.md`](DEPLOY.md)**.
Auto deploy setiap merge ke `main` (CI → SSH → backup → rebuild → health check → rollback otomatis):
**[`CICD.md`](CICD.md)**.

## Keamanan (ringkas)

- API key AI hanya di `.env` server; tidak pernah dikirim ke browser, tidak masuk database, log,
  atau backup. Server hanya menghubungi host provider yang diizinkan.
- AI hanya **mengusulkan** aksi (JSON); server memvalidasi, menjalankan dalam transaksi, mencatat
  undo. Hapus dan perubahan massal butuh tombol konfirmasi.
- Ingatan menolak password, PIN, token, nomor kartu, dan pola prompt injection.
- Sesi: token acak (server simpan hash), cookie `HttpOnly + Secure + SameSite=Strict`, header CSRF
  wajib, batas percobaan login, CSP ketat. Data tiap pengguna terisolasi; admin tidak bisa membaca
  isi milik pengguna lain. Akun & sesi admin terpisah dari akun pengguna (pengguna tidak bisa
  menjadi admin).

Detail: [PRD §7](docs/PRD.md#7-keamanan).

## Struktur

```
server/              Go: cmd/server (main), internal/{db,core,schedule,ai,assistant,scheduler,push,httpapi,webui}
web/                 Vue 3 + Vite (PWA) → build ke server/internal/webui/dist
Sources/AITodo/      aplikasi Mac: main.swift (AppKit) + Client.swift (hanya Foundation)
Resources/Info.plist versi aplikasi Mac (= VERSION)
Tests/ClientCheck/   uji klien Swift terhadap server asli
scripts/             build.sh, test-client.sh, sign-release.swift, deploy.sh, rollback.sh
docs/PRD.md          rancangan produk
docs/screenshots/    tangkapan layar PWA + ilustrasi aplikasi Mac
_todo/               tracker tahapan
Dockerfile, docker-compose.yml, .env.example, Makefile
```
