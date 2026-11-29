# Multi-user publik + enkripsi ujung ke ujung

> Status: **rencana / tech debt**, belum dikerjakan. Ditulis 2026-11-29.
> Acuan: Temu (`kikiraihan/lite-mac-os-live-companion`): pendaftaran sendiri (terbuka / undangan), admin terpisah
> total, E2EE per perangkat. Rencana sejenis untuk PasteLAN: `kikiraihan/mac-os-PasteLAN` → `_techdebt/multi-user.md`
> (pakai format kunci yang sama supaya kode bisa dipakai bersama).

## Apakah layak?

| | Layak? | Kenapa |
|---|---|---|
| Multi-user | **Ya, separuh sudah ada** | Sudah banyak akun, tabel `admins` terpisah, setiap query memakai `user_id`, admin tidak bisa membaca todo/chat/ingatan. Yang kurang: daftar sendiri, kuota AI, hapus akun, batas penyalahgunaan |
| E2E penuh **dengan asisten AI di server** | **Tidak** | Asisten, ringkasan pagi, MCP, pencarian chat (FTS5), dan `ScanMemory` semuanya berjalan di server dan harus membaca isi. Data juga dikirim ke provider AI (Kenari / Agnes / OpenRouter). Selama AI di server, server *pasti* melihat isi. Menyebutnya "end-to-end" akan menyesatkan pengguna |
| E2E untuk fitur tanpa AI (Kiriman) | **Ya** | Sama seperti PasteLAN, server hanya perantara |
| E2E penuh dengan **mode privat** (AI di perangkat / kunci AI milik pengguna, MCP mati) | **Bisa, tapi besar** | Perlu memindahkan asisten ke klien. Lihat tahap 4 |

Rekomendasinya: rilis publik dengan **jujur soal tingkat perlindungan per fitur**. Kiriman E2E, data lain
terenkripsi di disk (bukan E2E). E2E penuh hanya lewat "mode privat" yang mematikan AI server.

## 1. Multi-user untuk publik (tanpa E2E)

Sudah ada: `users` / `sessions` / `admins` / `admin_sessions`, admin dibuat hanya dari server, isolasi `user_id`,
`ai_calls` hanya metadata, ekspor ingatan.

Yang perlu ditambah:

- **Daftar sendiri** `POST /api/register` (username + password, sama dengan bentuk akun sekarang). Pengaturan admin:
  tertutup (bawaan, seperti sekarang: admin membuat akun) / undangan (kode, sekali pakai / N kali, kedaluwarsa) /
  terbuka. Batas per IP (/64 IPv6) per jam. Tanpa CAPTCHA pihak ketiga (CSP tanpa CDN).
- **Hapus akun sendiri** (konfirmasi password): semua baris `ON DELETE CASCADE` + token FCM + langganan push + klien
  OAuth/MCP milik pengguna. **Ekspor data** lengkap (todo, pengingat, catatan, chat, ingatan) sebagai JSON.
- **Lupa password**: tanpa email, reset hanya dari perangkat yang masih masuk, atau oleh admin (admin mengatur ulang
  password tanpa melihat data). Kalau pakai email → perlu SMTP + verifikasi (lihat "Belum diputuskan").
- **Kuota AI per pengguna**: biaya AI ditanggung server (`*_API_KEY` di environment). Di publik ini risiko terbesar.
  - Batas harian/bulanan per pengguna (jumlah panggilan dan token, dari `ai_calls.prompt_tokens/completion_tokens`),
    diatur admin per paket / per pengguna. Batas global harian sebagai rem darurat.
  - Pesan jelas saat habis ("Kuota asisten hari ini habis, todo manual tetap jalan"). Shortcut tanpa AI tetap
    berfungsi.
  - Opsi **BYOK** (kunci AI milik pengguna) **tidak** disimpan di server, karena itu melanggar aturan "API key AI hanya
    dari environment". BYOK hanya masuk akal di mode privat (AI dipanggil dari perangkat), lihat tahap 4.
- **Kuota data**: jumlah todo / catatan / pengingat aktif / chat / ingatan / sesi perangkat / klien MCP per pengguna.
  Pengingat interval dibatasi supaya penjadwal tidak dibanjiri (mis. minimum 15 menit, maksimum N pengingat aktif).
- **Batas login per akun** selain per IP.
- **Halaman `/privasi` & `/ketentuan`**: data apa yang disimpan, **data yang dikirim ke provider AI pihak ketiga**
  (dan kebijakan retensi provider itu), FCM (hanya nomor notifikasi), cara ekspor & hapus. Untuk pengguna Indonesia,
  UU PDP (UU 27/2022) relevan. Ini bukan nasihat hukum; cek sebelum rilis.
- **Admin**: daftar pengguna + pemakaian kuota (angka saja), nonaktifkan / hapus, mode pendaftaran, undangan. Tetap
  tanpa endpoint baca isi (aturan lama).
- **Tes isolasi** untuk setiap endpoint baru dan MCP (token MCP A tidak bisa membaca B).
- SQLite cukup untuk ribuan pengguna aktif. Pastikan WAL + `busy_timeout`, dan penjadwal berjalan per pengguna
  tanpa memindai seluruh tabel tiap menit.

## 2. Enkripsi di disk (bukan E2E, tapi menaikkan perlindungan)

Melindungi dari **cadangan database / disk yang bocor**, bukan dari server yang sedang berjalan atau admin VPS.

- Kolom isi (`todos.title/notes`, `notes.content`, `chat_messages.content`, `memories.*`, `clips.content`,
  `notifications.payload`) disegel AES-GCM dengan kunci per pengguna. Kunci per pengguna dibungkus kunci induk dari
  environment (`DATA_KEY`, perlakuan sama dengan API key: hanya environment, tidak di-log).
- Masalah: FTS5 (`chat_fts`) butuh teks polos. Pilihan: index di memori per sesi, atau terima bahwa index FTS tetap
  polos (catat). Keputusan pemilik.
- Label di UI & halaman privasi: "terenkripsi di server", **bukan** "end-to-end".

## 3. E2E untuk Kiriman

Kiriman (`clips`) tidak dibaca AI, kecuali MCP `send_to_devices` (MCP menulis kiriman).

- Kunci akun (AK) + kunci perangkat P-256, AES-256-GCM, kode pemulihan: **sama persis** dengan rencana PasteLAN
  (`_techdebt/multi-user.md` §3 di repo PasteLAN). Semua bawaan platform: CryptoKit (Mac), `javax.crypto` + Keystore
  (Android), WebCrypto + `CryptoKey` non-extractable di IndexedDB (web).
- `clips.content` menjadi `{v, kid, nonce, ct}`. Notifikasi kiriman: kotak masuk berisi ciphertext, perangkat
  mendekripsi. FCM tetap hanya nomor notifikasi (aturan lama).
- MCP `send_to_devices`: server tidak punya AK, jadi kiriman dari MCP **tidak bisa E2E**. Pilihan: tandai sebagai
  "dari AI, tidak terenkripsi", atau matikan tool itu untuk akun yang mengaktifkan Kiriman E2E.
- Catatan jujur yang sama dengan PasteLAN: E2E di PWA lebih lemah dari aplikasi native, karena JS dikirim oleh server.

## 4. Mode privat (E2E penuh, opsional per akun)

Untuk pengguna yang lebih memilih privasi daripada asisten server. Saat diaktifkan:

- Judul / detail todo, pengingat, catatan, ingatan dienkripsi di perangkat dengan AK. Server menyimpan ciphertext.
- **Yang tetap polos (metadata, supaya server bisa menjadwal)**: waktu tenggat, aturan jadwal pengingat, status
  selesai, disematkan, urutan, kategori (atau kategori juga dienkripsi = pengelompokan dihitung di klien).
- Notifikasi pengingat: server mengirim "Pengingat" + id. Perangkat mengambil dan mendekripsi judul dari salinan
  lokal sebelum menampilkan. Android sudah memakai kotak masuk (`notifications`); Mac sudah punya rencana notifikasi
  lokal; web lewat service worker.
- **Asisten**: dimatikan, atau dijalankan di perangkat dengan **kunci AI milik pengguna (BYOK) yang hanya disimpan di
  perangkat** (Keychain / Keystore / IndexedDB). Perangkat memanggil provider langsung. Konsekuensi:
  - Logika `internal/assistant` (rencana aksi, whitelist, `toOps`, `preview`, undo) harus ada di klien juga. Validasi
    tetap lewat `internal/core` di server untuk bagian yang polos. Bagian terenkripsi divalidasi di klien.
  - CSP `connect-src` web harus mengizinkan host provider (pakai daftar yang sama dengan `providerDefs`).
  - `ScanMemory` (pemindai rahasia & injeksi) dijalankan di klien. Polanya dibagikan dari server sebagai data.
- **MCP** mati (server tidak bisa membaca apa pun untuk AI lain). **Pencarian** di klien.
- **Ringkasan pagi / dorongan terlambat**: hanya teks umum ("3 todo jatuh tempo hari ini"), judul diisi di perangkat.
- Pindah ke mode privat = migrasi data di perangkat (enkripsi ulang lalu unggah). Keluar = dekripsi lalu unggah
  polos, dengan konfirmasi yang jelas.

Ini perubahan terbesar. Kerjakan hanya kalau tahap 1–3 sudah stabil dan memang ada permintaan.

## Tahapan & versi

1. **Tahap 1** (fitur baru → naik `b`): daftar sendiri (undangan dulu), hapus akun, ekspor, kuota AI & data, batas,
   halaman privasi. Setelah ini **boleh rilis publik** dengan label jujur "data tersimpan di server, AI diproses oleh
   provider pihak ketiga".
2. **Tahap 2** (`b`): enkripsi di disk.
3. **Tahap 3** (`b`): Kiriman E2E (bersama PasteLAN, format kunci sama).
4. **Tahap 4** (kemungkinan `a`, karena format data berubah): mode privat.

Tracker kerja dibuat di `_todo/multi-user/00-tracker.md` saat mulai dikerjakan, dan ringkasannya masuk
`_todo/00-tracker.md`.

## Belum diputuskan (tanya pemilik)

- Model biaya AI untuk publik: gratis dengan kuota kecil, berbayar, atau hanya BYOK di mode privat.
- Provider AI mana yang boleh untuk publik (kebijakan retensi / pelatihan data tiap provider).
- Username saja (seperti sekarang) atau email + verifikasi (butuh SMTP).
- FTS5 tetap polos atau diganti saat enkripsi di disk.
- MCP `send_to_devices` untuk akun dengan Kiriman E2E: tandai tidak terenkripsi, atau matikan.
- Apakah mode privat memang dibutuhkan, atau cukup tahap 1–3 dengan label yang jujur.
- Satu server publik milik pemilik, atau tetap "pasang sendiri" + server publik sebagai pilihan.
