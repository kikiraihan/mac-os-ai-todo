# Tracker — AI Todo

Rancangan: [`../docs/PRD.md`](../docs/PRD.md). Perbarui setiap tugas selesai.

## v0.1.0 — server + PWA ✅

- [x] PRD v1 → v2 (stack Go + Vue + SQLite, peran admin/user, katalog model, ingatan, manual)
- [x] SQLite: pengguna, sesi, todo, pengingat, katalog model, chat (+FTS5), batch aksi, ingatan, push
- [x] Jadwal pengingat (sekali/harian/mingguan/bulanan/tahunan/interval, until/count) + tes
- [x] Client AI kenari / Agnes / OpenRouter: fallback, allowlist host, toleran balasan aneh + tes
- [x] Asisten: rencana aksi JSON, whitelist, konfirmasi, undo, putaran data, shortcut tanpa AI + tes
- [x] Ingatan ala Hermes: profil/catatan berbatas, pemindai rahasia & injeksi, persona, pencarian chat + tes
- [x] Penjadwal: pengingat, tenggat, ringkasan pagi, dorongan terlambat; Web Push per pengguna
- [x] HTTP API + keamanan (CSRF, sesi hash, batas login, isolasi, penjaga admin) + tes
- [x] PWA Vue: Asisten, Todo, Pengingat, Ingatan, Pengaturan; admin: Ringkasan, Pengguna, Model AI, Asisten
- [x] E2E Chromium terhadap server asli (desktop & HP)
- [x] Dockerfile, docker-compose, .env.example, Makefile (`backup` aman saat berjalan), CI

## v0.2.0 — aplikasi Mac

- [x] Server: `POST /api/login/device` (login password → token perangkat) + tes
- [x] `Client.swift` (Foundation): API, long-poll, pengelompokan todo, rencana notifikasi; diuji di Linux terhadap server asli
- [x] Menu bar + badge, centang cepat (⌥ = buka web), tambah todo manual, pengingat berikutnya
- [x] Panel chat (hotkey ⌥⌘T) dengan konfirmasi / batal / undo kartu aksi
- [x] Notifikasi lokal (pengingat + tenggat) dengan tombol Selesai / Tunda 10 mnt
- [x] Token di Keychain, buka saat login, cek pembaruan (Ed25519, pola PasteLAN)
- [x] Workflow macOS: tes klien, build universal, rilis otomatis
- [ ] Pemilik: buat kunci tanda tangan (`swift scripts/sign-release.swift keygen`), isi `Updater.publicKey`
      dan secret `AITODO_SIGNING_KEY` supaya update otomatis aktif
- [ ] Uji manual di Mac sungguhan

## v0.3.0 — log admin (pola Racik)

- [x] AI Call Log: setiap request keluar ke provider AI dicatat (metadata saja, tanpa isi prompt/jawaban)
      lewat `ai.Registry.Recorder` → antrean asinkron → tabel `ai_calls`; retensi `AI_CALL_LOG_RETENTION_DAYS`
- [x] System Log: ring buffer 3000 baris log server di memori, password & key disembunyikan
- [x] Endpoint admin + halaman Admin → AI Call Log & System Log + tes
- [x] Daftar model Agnes: coba ulang sekali saat 5xx, pesan error gaya new-api/HTML terbaca, model gambar/video
      dibuang, model Agnes ditandai gratis (sebelumnya daftar kosong karena filter "Gratis saja")

## v0.4.0 — UI Mac baru & pilihan model lebih jelas

- [x] Mac: klik ikon menu bar = popover dengan tab **Chat** (gaya Claude: gelembung pengguna di kanan, jawaban AI
      penuh lebar, kotak input di bawah) dan **Manual** (tambah todo + daftar, klik lingkaran = selesai)
- [x] Mac: tombol buka di browser & Pengaturan di header popover; klik kanan ikon = menu singkat
- [x] Mac: jendela Pengaturan terpisah (Umum, Akun, Tentang — pola PasteLAN)
- [x] Admin → Model AI: tombol **Jadikan utama**, tag **dipakai sekarang**, petunjuk API key; Admin → Asisten
      mengarahkan ke halaman Model AI
- [ ] Uji manual popover & Pengaturan di Mac sungguhan

## v0.4.1 — perbaikan popover & input kaca

- [x] Klik kiri ikon tidak membuka apa-apa: `UI.scroll` mem-pin isi ke dokumen scroll tanpa `addSubview` →
      exception constraint ditelan AppKit, popover batal. `UI.pin` kini selalu memasukkan view ke induknya
- [x] Input chat & bar aksi = kaca gaya Apple (Liquid Glass di macOS 26, NSVisualEffectView di versi lama),
      melayang di atas chat sehingga teks yang lewat di belakangnya buram
- [x] Update: alasan update otomatis tidak bisa jalan ditampilkan (bukan diam-diam membuka GitHub)
- [x] Update otomatis memakai kunci tanda tangan yang sama dengan PasteLAN (`Updater.publicKey`)
- [ ] Pemilik: buat secret `AITODO_SIGNING_KEY` di repo ini = isi `~/.pastelan-signing-key` (sama dengan
      `PASTELAN_SIGNING_KEY`). Versi 0.4.0 yang sudah terpasang masih tanpa kunci → pasang 0.4.1 manual sekali

## v0.5.0 — akun admin terpisah & Ingatan di Mac

- [x] Akun admin terpisah dari akun pengguna: tabel `admins` + `admin_sessions`, cookie `aitodo_admin`
      (`Path=/api/admin`), token `aia_`, tanpa Bearer. Endpoint pengguna menolak sesi admin & sebaliknya
- [x] Admin hanya dibuat dari server (`ADMIN_*` saat belum ada admin, `aitodo admin <username>`) atau oleh
      admin lain (Admin → Akun admin); peran tidak bisa diubah dari akun pengguna; minimal satu admin aktif
- [x] Migrasi otomatis: `users.role = admin` → akun admin (username & password sama); akun lama tetap
      pengguna biasa beserta todo, chat, ingatan, dan token Mac
- [x] Web: mode admin (`/admin`, login `/admin/masuk`) & mode pengguna (`/`), tombol pindah mode kalau
      kedua akun sudah masuk; halaman Akun admin
- [x] Mac: tab **Ingatan** di Pengaturan (lihat, tambah, ubah, hapus, ekspor .md) + menu klik kanan
      "Ingatan AI…"; endpoint ingatan di `Client.swift` + tes klien
- [x] OpenUI dicatat sebagai tech debt (`_tech_deb/01-openui-chat-mac.md`)
- [ ] Uji manual tab Ingatan di Mac sungguhan
- [ ] Pemilik: setelah deploy, masuk lagi di `/admin` (password sama dengan sebelumnya)

## v0.5.1 — hapus riwayat chat di Mac

- [x] Popover: tombol ikon tempat sampah "Hapus riwayat chat" di header (aktif hanya di tab Chat, saat
      terhubung, tidak busy) + konfirmasi; menu klik kanan "Hapus riwayat chat…"
- [x] `Client.swift`: `clearChat()` → `DELETE /api/chat` (endpoint lama, server tidak diubah) + tes klien
- [x] Catatan: server ikut menghapus semua kartu aksi — aksi pending batal tanpa dijalankan, aksi yang
      sudah jalan tidak bisa di-undo lagi; disebut di teks konfirmasi Mac
- [ ] Uji manual tombol & menu di Mac sungguhan

## v0.6.0 — daftar todo Hari ini | Semua di tab Manual

- [x] Tab Manual: filter kecil **Hari ini | Semua** (`NSSegmentedControl` kecil di bawah kartu tambah, dengan
      jumlah). Hari ini (bawaan) = terlambat + hari ini + 3 pengingat berikutnya; Semua = semua todo terbuka
      per tanggal (Besok, Rab 5 Nov, …) + tanpa tenggat, maks. 200 baris lalu tautan ke browser
- [x] Pilihan filter diingat (`LocalPrefs.showAllTodos`); saat hari ini kosong ada tautan "Lihat N todo lainnya"
- [x] `TodoBuckets.upcomingByDay` & `total` di `Client.swift` + tes klien
- [x] AGENTS.md: prinsip desain gaya Apple (simpel, intuitif, rapi)
- [x] Input chat Mac: ↩ kirim, ⇧↩ (atau ⌥↩) baris baru; kapsul input tumbuh sampai 6 baris lalu menggulir,
      ikon & tombol kirim menempel di baris terakhir
- [x] Mode ubah todo di tab Manual Mac: tahan ⌥ → ○ jadi ✎ (klik = ubah), klik dua kali judul, atau klik
      kanan → Ubah… / Tandai selesai. Kartu ubah menggantikan barisnya: judul, kategori (combo box daftar
      yang ada), prioritas, ☑ Tanggal (NSDatePicker + kalender), ☑ Jam (NSDatePicker 24 jam); ↩ simpan, esc batal.
      Selama mengubah, sinkron tidak membangun ulang daftar. `Client.swift`: `updateTodo` (PUT) + tes klien
- [x] Web: klik di mana saja pada kolom tanggal/jam membuka picker (`pickers.js`, desktop); pengingat
      "Sekali" memakai satu datetime picker (`datetime-local`)
- [x] AGENTS.md: aturan picker tanggal/jam & pola ⌥
- [ ] Uji manual filter, input multi-baris, & mode ubah di Mac sungguhan

## v0.7.0 — web HP gaya iOS & tab Todo di Pengaturan Mac

- [x] Web HP: menu pindah ke atas (segmented control kaca), gestur geser ala iOS (`SwipeRow`: kanan =
      selesai/jeda, kiri = ubah·tunda·hapus, geser penuh = langsung), filter todo = carousel chip, tambah cepat
      dengan segmented tanggal, kotak centang bulat, tombol Hapus di lembar ubah todo & pengingat, toast di atas,
      input 16px, theme-color ikut mode terang/gelap. Diperiksa dengan Playwright (iPhone 13, terang & gelap)
- [x] Mac: tab **Todo** di Pengaturan — kelola lengkap (filter Hari ini/Akan datang/Tanpa tenggat/Semua/Selesai,
      cari, kategori, ⌘N tambah, klik dua kali/↩ ubah lewat lembar, spasi selesai/buka lagi, ⌫ hapus, klik kanan,
      arsipkan yang selesai); menu klik kanan "Kelola semua todo…". `Client.swift`: todos(status:), createTodo
      lengkap, reopen, deleteTodo, archiveDone + tes klien
- [ ] Uji manual tab Todo di Mac sungguhan
- [ ] Uji gestur geser di iPhone & Android sungguhan

## v0.7.1 — bar undo Mac bisa ditutup & perbaikan notifikasi PWA

- [x] Mac: tombol ✕ di bar "Aksi terakhir sudah dijalankan" — menutup bar tanpa membatalkan aksi (masih bisa
      `/undo`); id kartu yang ditutup diingat (`LocalPrefs.dismissedUndoBatch`) supaya tidak muncul lagi
- [x] Server push: klaim VAPID `sub` jadi `mailto:mailto:…` (webpush-go menambah awalan sendiri) → Apple
      menolak 403; sekarang awalan dibuang (`subscriberClaim`). Langganan hanya dihapus saat 404/410, bukan
      401/403 (dulu notifikasi diam-diam berhenti). Galat layanan push dicatat + dikembalikan ke "Kirim tes"
- [x] Allowlist endpoint: Chrome baru memberi endpoint `*.google.com/fcm/send/…` (mis. jmt17.google.com) yang
      dulu ditolak 400 → notifikasi di Chrome tidak bisa dinyalakan
- [x] Web: `src/push.js` — langganan disinkron ulang ke server setiap app dibuka/masuk (langganan server ikut
      terhapus saat sesi keluar/kedaluwarsa), ganti langganan kalau kunci VAPID server berubah, "Kirim tes"
      sinkron dulu. Service worker: tombol Selesai/Tunda membuka app kalau API gagal (mis. 401),
      `pushsubscriptionchange` mendaftarkan langganan baru. Tes `internal/push` (layanan push tiruan)
- [x] E2E Chromium terhadap server asli: nyalakan → kirim tes ke FCM sungguhan (`sent: 1`) → push sampai ke
      service worker (judul, isi, tombol Selesai / Tunda 10 mnt) → logout/login → sinkron otomatis → matikan
- [ ] Uji manual di Mac sungguhan
- [ ] Uji notifikasi di iPhone (PWA di Layar Utama) setelah deploy

## v0.8.0 — contoh pertanyaan di chat Mac & filter Pengingat

- [x] Mac: carousel chip kaca **contoh pertanyaan** di atas kotak input chat (`SuggestionBar`), sama dengan
      chip di web + "Todo besok apa?" & "Pengingat apa saja yang aktif?". Klik = langsung kirim; geser ke
      samping (trackpad atau roda mouse), tepi memudar menandakan masih ada chip lain. Sembunyi saat mengetik
      atau saat menunggu konfirmasi; klik kanan → Sembunyikan, nyalakan lagi di Pengaturan → Umum
      (`LocalPrefs.showSuggestions`)
- [x] Mac tab Manual: pengingat yang terkait todo tidak lagi didaftar terpisah — cukup ikon 🔔 + waktu berbunyi
      berikutnya di baris todo-nya (tooltip = jadwal). Pengingat tanpa todo pindah ke filter baru **Pengingat**
      (`Hari ini | Semua | Pengingat`): Akan berbunyi (urut waktu) & Dijeda, tautan "Kelola pengingat di browser";
      kartu tambah todo disembunyikan di filter ini. Pilihan filter diingat (`LocalPrefs.manualScope`).
      `Client.swift`: `Reminder` + `reminders()` (GET /api/reminders), ikut disinkron di `Store.refresh` + tes klien
- [ ] Uji manual carousel di Mac sungguhan (macOS 26 Liquid Glass & versi lama)
- [ ] Uji manual ikon 🔔 & filter Pengingat di Mac sungguhan

## v0.9.0 — detail & salin todo, tab Todo | Pengingat, kelola pengingat di Mac

- [x] **Detail todo** (kolom `notes`, opsional; maks 5000 karakter): link, rincian, daftar catatan.
      AI: `todo.update` + `addNotes` menambah detail di bawah yang lama tanpa menimpa (`core.TodoInput.AppendNotes`,
      juga di API), alias `detail`; aturan prompt no. 10; bila admin tidak mengirim isi catatan ke AI, DATA
      memberi tanda `hasNotes`. Tes `TestTodoDetailAppend` (tambah, ringkasan "Detail ditambahkan", undo)
- [x] Mac: tanda **≡ Detail** di baris todo → klik = pratinjau (NSPopover: judul, info, detail dengan link bisa
      diklik & daftar •, tombol Salin / Ubah…); arahkan mouse = tooltip detail. Kolom Detail juga di kartu ubah
      cepat (↩ = baris baru)
- [x] Salin todo (judul + baris kosong + detail): Mac klik kanan → Salin, tahan ⌥ → Salin judul saja; ⌘C di
      pratinjau (tanpa pilihan = semua) & di Pengaturan → Todo (baris terpilih); umpan balik di baris status.
      Menu Edit tak terlihat (`AppDelegate.editMenu`) supaya ⌘C/⌘V/⌘X/⌘A/⌘Z bekerja di aplikasi menu bar
- [x] Web: tanda **Detail** di baris (klik = buka/tutup detail di tempat, link bisa diklik — `DetailText.vue` tanpa
      v-html, tombol Salin), tombol salin di baris (desktop, ⌥-klik = judul saja), Salin di lembar ubah,
      label "Catatan" → "Detail (opsional)". Dicek Playwright (desktop, iPhone 13, gelap)
- [x] Mac popover jadi tiga tab **Chat | Todo | Pengingat** (dulu Chat | Manual). Satu tujuan per tab; "Selesai"
      selalu filter paling ujung: Todo = `Hari ini | Semua | Selesai`, Pengingat = `Aktif | Selesai`. Di Selesai,
      klik ✓ = batalkan (todo dibuka lagi / pengingat aktif lagi; jadwal yang sudah lewat → tawaran "Ubah jadwal…").
      Pilihan filter per tab diingat (`LocalPrefs.todoScope`, `reminderScope`)
- [x] Klik teks todo / pengingat = **salin** (⌥-klik = judul saja), teks berkedip + "Judul & detail disalin";
      klik dua kali tetap ubah, ikon ○ tetap selesai. Klik pada tombol Detail tidak ikut menyalin
- [x] Pengaturan → tab **Pengingat** (`ReminderPage`): Aktif | Selesai, cari, + baru (⌘N), klik dua kali / ↩ ubah,
      spasi selesai/aktifkan lagi, ⌫ hapus (konfirmasi), ⌘C salin. Lembar `ReminderEditor`: judul, pesan, **todo
      terkait** (supaya 🔔 tampil di todo-nya), jadwal Sekali / Tiap hari / Tiap minggu (pilih hari) / Tiap bulan;
      jenis lain (interval, tahunan) tetap diubah lewat web. Menu ikon: "Kelola pengingat…"
- [x] 🔔 + waktu berikutnya juga di daftar Pengaturan → Todo. `Client.swift`: `ReminderSchedule`, `createReminder`,
      `updateReminder`, `deleteReminder`, `Todo.completedAt` + tes klien (selesai/aktifkan, ubah & kaitkan ke todo,
      jadwal lewat ditolak, mingguan, hapus)
- [ ] Uji manual pratinjau detail, menu Salin (⌥), ⌘C/⌘V di Mac sungguhan
- [x] Pintasan standar di popover & jendela Mac: ⌘C / ⌘V / ⌘X / ⌘A / ⌘Z / ⇧⌘Z / ⌘W lewat monitor lokal
      (`installEditShortcuts`) + menu Edit tak terlihat sebagai cadangan
- [ ] Uji manual tiga tab popover, klik-salin, tab Pengingat di Pengaturan di Mac sungguhan
- [ ] Uji manual ⌘C/⌘V/⌘X/⌘A/⌘Z di input chat, kolom tambah todo, kartu ubah, lembar Pengaturan
- [x] 0.9.1: popover Mac ikut tertutup saat indikator menu bar lain diklik (monitor klik global selama popover
      tampil, dilepas saat tertutup)
- [ ] Uji manual: buka popover → klik indikator lain / Wi-Fi / jam → popover tertutup
- [x] 0.9.2: kartu tambah todo di tab Todo popover Mac **disembunyikan bawaan**; tombol ＋ di header (hanya tab Todo,
      bukan filter Selesai) / ⌘N membuka kartu & fokus ke judul, ＋ lagi atau Esc menutup (isian dikosongkan).
      Kartu tetap terbuka setelah Tambah (bisa menambah beruntun); pindah tab = tertutup
- [ ] Uji manual: ＋ / ⌘N / Esc di tab Todo popover Mac sungguhan
- [x] 0.10.0: daftar tab Todo popover Mac bisa **dikelompokkan menurut Waktu (bawaan) atau Kategori**
      (`LocalPrefs.todoGroup`). Pilih lewat klik kanan filter Hari ini | Semua | Selesai, atau Pengaturan → Umum →
      "Kelompokkan todo". Mode Kategori: kelompok urut abjad, "Tanpa kategori" paling bawah, di dalamnya urut tenggat;
      baris menulis "Terlambat" / "hari ini" karena judul tanggal tidak ada, kategori tidak diulang di baris.
      Filter Selesai tetap urut waktu selesai
- [ ] Uji manual: klik kanan filter → Kategori, Pengaturan → Umum, di Mac sungguhan

- [x] 0.12.0: popover Mac — **tambah cepat di tab Pengingat** (＋ / ⌘N: judul + Kapan Hari ini/Besok/Lusa/Tiap hari
      + time picker), jam di kartu tambah todo kini **time picker** (centang "Jam") bukan ketik HH:MM, dan
      **"Isian lengkap…"** (atau ⌥-klik ＋) di kedua tab: form lengkap di tempat kartu (todo: detail, kategori,
      prioritas, tanggal & jam picker; pengingat: pesan/detail, todo terkait, jadwal sekali/harian/mingguan/bulanan).
      "Pengingat baru…" di daftar kini membuka form ini (bukan lembar Pengaturan)
- [ ] Uji manual di Mac sungguhan: ＋ / ⌘N / ⌥-klik ＋ / Esc di tab Todo & Pengingat, isian lengkap, picker jam
- [x] 0.12.1: perbaikan build Mac (rusak sejak 0.11.0): `.resume()` berlebih setelah `macDownload` di `Updater.install`
- [x] 0.12.2: tab Pengingat popover Mac — tautan "Pengingat baru…" kini membuka **kartu tambah cepat** (sama dengan
      tab Todo / ＋), bukan langsung form lengkap; "Isian lengkap…" tetap di kartu (⌥-klik tautan = langsung form
      lengkap). Dari filter Selesai otomatis pindah ke Aktif (dulu membuka lembar Pengaturan)
- [x] 0.13.0: kartu tambah cepat tab Pengingat (popover Mac) punya pilihan **Todo terkait**. Memilih todo mengisi
      judul yang masih kosong dengan judul todo, dan Kapan + jam dengan tenggat todo (hari ini/besok/lusa, jam belum
      lewat) selama belum diubah pengguna. Todo terkait ikut terbawa ke "Isian lengkap…"; setelah Tambah muncul
      "🔔 di todo …" karena pengingat milik todo tampil di baris todo-nya
- [ ] Uji manual di Mac sungguhan: Todo terkait di kartu cepat Pengingat
- [x] 0.13.0: PWA chat — **Enter tidak langsung mengirim** (Enter = baris baru, kirim lewat tombol Kirim;
      pintasan ⌘/Ctrl+Enter). Kotak pesan tumbuh mengikuti isi sampai batas tinggi
- [x] 0.14.0: PWA — **pembaruan tidak lagi telat**. Service worker mode `prompt` + registrasi lewat
      `virtual:pwa-register` (`web/src/update.js`): cek pembaruan saat dibuka, setiap kembali dari latar belakang
      (iPhone tidak mengecek sendiri), dan tiap jam; versi baru yang ditemukan ≤15 dtk setelah dibuka langsung dipasang
      (kecuali sedang mengetik), selain itu toast. Pengaturan → **Pembaruan aplikasi**: versi, Periksa pembaruan,
      Perbarui sekarang, Muat ulang paksa (hapus cache, SW & langganan push tetap). Diuji Playwright: server 0.14.0 → 0.14.1
- [ ] Uji manual di iPhone (PWA terpasang): update sampai tanpa tutup-buka berkali-kali
- [x] 0.14.1: popover Mac — pratinjau **Detail** kadang membuat popover utama macet (tidak bisa diklik). Penyebab:
      daftar dibangun ulang (sinkron / ganti filter) saat pratinjau terbuka → tombol jangkarnya lepas dari jendela.
      Kini pratinjau dipindah ke tombol Detail baris baru (atau ditutup bila todo berubah/hilang), ikut ditutup saat
      popover utama ditutup, dan fokus dikembalikan ke popover utama setelah pratinjau tertutup
- [ ] Uji manual di Mac sungguhan: buka Detail lalu tunggu sinkron / ubah todo dari web — popover tetap bisa diklik
- [x] 0.14.2: aplikasi menu bar Mac lebih hemat — selama popover tertutup, daftar todo tidak lagi digambar ulang di
      setiap sinkron (ditandai, lalu dibangun sekali sebelum popover tampil); jadwal notifikasi yang isinya sama tidak
      dicocokkan ulang ke Notification Center (tetap dicek ulang paling lambat tiap 15 menit). Long-poll (25 dtk) &
      timer 15 menit sudah hemat, tidak diubah
- [ ] Uji manual di Mac sungguhan: ubah todo dari web saat popover tertutup → buka popover, daftar sudah terbaru
- [x] 0.15.0: popover Mac tab Pengingat — filter **Hari ini | Semua | Selesai** (seperti tab Todo, menggantikan
      Aktif | Selesai). Hari ini = pengingat tanpa todo yang berbunyi hari ini (kosong → tautan "Lihat N pengingat
      lainnya"); Semua = semua pengingat aktif, termasuk milik todo (🔔 judul todo), dikelompokkan per hari lalu
      "Tanpa jadwal". Pilihan lama Selesai tetap diingat (kunci prefs baru `reminderFilter`)
- [ ] Uji manual di Mac sungguhan: tab Pengingat → Semua menampilkan pengingat besok & milik todo
- [x] 0.16.0: popover Mac — **urutan manual** todo & pengingat: tahan ⌃ → lingkaran jadi ≡, seret untuk memindah
      di dalam kelompoknya (Hari ini, Besok, kategori, …); jalan lain klik kanan → Urutkan (Paling atas, Naikkan,
      Turunkan, Paling bawah, Urutan bawaan). Disimpan di Mac ini saja; todo/pengingat baru tetap di posisi
      bawaannya (menurut waktu). Logika `ManualOrder` (Client.swift) diuji di `Tests/ClientCheck`
- [ ] Uji manual di Mac sungguhan: tahan ⌃ lalu seret ≡ (juga ⌃-klik tidak membuka menu di pegangan), urutan
      bertahan setelah sinkron & buka-tutup popover
- [x] 0.17.0: popover Mac — **cari** di tab Todo & Pengingat: tombol 🔍 di header (⌘F) membuka kolom cari di atas
      filter (bawaan tersembunyi). Menyaring daftar yang sedang tampil (Hari ini / Semua / Selesai) — todo: judul,
      detail, kategori; pengingat: judul, pesan, jadwal, judul todo terkait. Semua kata harus ada (urutan bebas, abaikan
      huruf besar & aksen); angka di filter ikut hasil; hasil di luar filter → tautan "… cocok di Semua". Esc = kosongkan,
      Esc lagi = tutup; ganti tab = tutup. Urutan manual nonaktif selama mencari. Tombol 🗑 kini hanya tampil di tab
      Chat (slotnya dipakai 🔍). Logika `TextSearch` (Client.swift) diuji di `Tests/ClientCheck`
- [ ] Uji manual di Mac sungguhan: ⌘F di tab Todo & Pengingat, ketik / ⓧ / Esc, sinkron saat mencari
- [x] 0.18.0: popover Mac — tombol **↻ sinkron ulang** di samping ⚙ (⌘R; juga "Sinkronkan sekarang" di menu klik
      kanan ikon menu bar): ambil ulang todo, pengingat, dan riwayat chat (tab Chat) dari server; hasil di baris status
      ("Data sudah terbaru" / "Gagal sinkron: …"). Long-poll yang sedang jeda karena offline dimulai ulang. Lebar tab
      header 88 → 80 supaya muat
- [ ] Uji manual di Mac sungguhan: ↻ / ⌘R di ketiga tab, matikan Wi-Fi → ↻ → nyalakan → ↻ langsung tersinkron
- [x] 0.18.1: popover Mac — kolom **cari selalu tampil** di samping filter (Hari ini | Semua | Selesai), tidak lagi di
      balik tombol 🔍 (tombolnya dihapus dari header). Popover dibuka / kartu tambah ditutup → kursor langsung di kolom
      cari, tinggal mengetik; ⌘F = fokus lagi (isi lama terpilih). Esc kosongkan, Esc lagi = tutup popover
- [ ] Uji manual di Mac sungguhan: buka popover tab Todo → langsung ketik; ⌘N / ＋ lalu Esc → kembali ke kolom cari
- [x] 0.18.2: popover Mac — ikon kiri baris todo & pengingat (○ / ≡ urutkan / ✎ ubah) sejajar rata atas dengan baris
      pertama judul: kotak ikon tetap 18 × tinggi baris (`ListRow.lineHeight`), ikon di tengahnya — tidak bergeser lagi
      saat ikon berganti ukuran atau judul berlipat
- [ ] Uji manual di Mac sungguhan: tab Todo & Pengingat, tahan ⌃ / ⌥ → ikon tetap sejajar dengan baris pertama judul
- [x] 0.19.0: aplikasi Mac — **pintasan bisa diatur** di tab baru Pengaturan → **Pintasan** (perekam gaya System
      Settings: klik → tekan kombinasi; ⌫ = matikan, Esc = batal; Kembalikan bawaan). Bawaan tetap: ⌥⌘T asisten,
      ⌘N baru, ⌘F cari, ⌘R sinkron. Baru: **⇧⌥⌘T buka / tutup popover** (sama dengan klik ikon menu bar, tab terakhir)
      dari aplikasi mana pun, **⌘1 / ⌘2 / ⌘3** = tab Chat / Todo / Pengingat, **⌃⇥ / ⌃⇧⇥** = tab berikutnya /
      sebelumnya. Ditolak: tanpa ⌘/⌃ (kecuali F1–F15), pintasan standar macOS (⌘C, ⌘W, ⌘Q, …), bentrok dengan aksi
      lain, atau hotkey global yang sudah dipakai aplikasi lain. Sakelar lama "Pintasan ⌥⌘T" (Umum) diganti tab ini
      (posisi mati dibawa sebagai pintasan asisten kosong). Model & validasi `KeyCombo` / `Shortcuts` di Client.swift,
      diuji di `Tests/ClientCheck`
- [ ] Uji manual di Mac sungguhan: ⇧⌥⌘T dari app lain, ⌘1–3 & ⌃⇥ di popover (juga saat mengetik di chat), ubah ⌘N
      jadi ⇧⌘N → tooltip & menu klik kanan ikut berubah, rekam ⌘C → ditolak, matikan ⌥⌘T → tidak membuka popover
- [x] 0.20.0: **pilihan model AI di chat & default pribadi pengguna** —
      - **Server**: kolom `ai_models.visible` (bawaan `1`, migrasi otomatis) untuk mengatur model mana yang tampil di pilihan chat;
        `GET /api/me` mengembalikan `ai` (`enabled`, `defaultModelId`, `defaultModelLabel`, `models`); `PUT /api/me/prefs`
        menerima `defaultModelId` (`0` = ikut bawaan server, `>0` = override default pribadi pengguna); `POST /api/chat` menerima
        `modelId` per pesan (fallback tetap jalan ke model aktif lain); `Hub.BumpAll()` membangunkan klien saat admin mengubah model.
      - **Admin**: di Admin → Model AI, checkbox "Tampilkan di pilihan model chat" (modal Tambah & Ubah, tag `tersembunyi` bila mati),
        urutan paling atas tetap menjadi model default server.
      - **Mac**: pemilih model compact gaya Claude/Gemini (`[✨ Nama model ▾]`) di baris bawah kotak input tab Chat — bisa ganti model
        untuk chat ini, langsung "Jadikan bawaan saya", atau "Ikuti bawaan server"; juga dropdown **Model bawaan** di Pengaturan → Umum
        (tersinkron ke server).
      - **Web**: pemilih model compact di composer Chat & dropdown **Model bawaan** di Pengaturan → Asisten AI.
- [ ] Uji manual di Mac sungguhan: pilih model di tab Chat popover, jadikan bawaan saya, cek sinkron di Pengaturan → Umum & Web

- [x] 0.21.0: **Catatan** — setara todo tapi tanpa waktu (teks umum, kumpulan link). Server: tabel `notes`
      (judul, isi ≤20.000, kategori, disematkan; judul kosong = baris pertama isi), `internal/core/notes.go`
      (validasi + undo), `GET/POST/PUT/DELETE /api/notes` (selalu per `user_id`). Asisten: `note.create / update
      (addContent) / pin / unpin / delete / list` (hapus selalu dikonfirmasi), catatan masuk DATA (isinya hanya bila
      admin menyalakan "Kirim detail todo & isi catatan ke AI"), perintah tanpa AI `/catat <teks>`. Web: halaman
      **Catatan** (`/catatan`, menu atas di HP): tambah cepat (link → isi, bisa diklik), chip Semua | Disematkan |
      kategori (diingat), cari, geser kanan = sematkan / kiri = ubah·hapus, salin "Judul + isi". Mac: tab **Catatan**
      di popover (`Notes.swift`; ⌘4): ＋ kartu cepat / Isian lengkap…, Semua | Disematkan + cari, 📌 sematkan, klik =
      salin, klik dua kali = ubah, klik kanan → Lihat isi / Ubah / Salin / Sematkan / Hapus…; klik kanan ikon → Catatan
- [ ] Uji manual di Mac sungguhan: header 4 tab (Chat | Todo | Pengingat | Catatan) + ＋ 🌐 ↻ ⚙ muat tanpa terpotong;
      tab Catatan: tambah link, ubah, sematkan, hapus, ⌘4 / ⌃⇥, ⌘F, Esc
- [ ] Belum: halaman kelola catatan di jendela Pengaturan Mac (seperti Pengaturan → Todo) — saat ini cukup popover & web
- [x] 0.21.1: audit keamanan setelah Catatan — tidak ada temuan kritis (isolasi `user_id`, CSRF, undo, link hanya
      http/https, tanpa `v-html` sudah aman). Hardening: batas 5.000 catatan per pengguna (`core.MaxNotesPerUser`),
      batas body API 64 → 128 KB supaya isi catatan maksimal (20.000 karakter non-ASCII/emoji) tidak ditolak sebagai
      "body JSON tidak valid"; `NotesPane(app: self.app)` eksplisit di lazy closure
- [ ] Pemilik: GitHub Actions berhenti jalan sejak 21 Nov (semua job gagal ±2 detik tanpa log — cek billing / menit
      Actions di Settings → Billing). Akibatnya kode Swift Catatan belum pernah dikompilasi & deploy #39 belum jalan

- [x] 0.22.0: **aplikasi Android, Kiriman antarperangkat, dan MCP untuk AI lain** —
      - **Server**: kotak masuk notifikasi (`notifications`, `GET /api/notifications?after=`) — semua notifikasi lewat
        `push.Service.Notify` (kotak masuk + Web Push + FCM), pengirim bisa dikecualikan per sesi. **Kiriman** (`clips`,
        `core.CreateClip`, `/api/clips`, 7 hari / 50 terbaru). **FCM HTTP v1** (`internal/fcm`, `FCM_CREDENTIALS` +
        pengenal Android dari env; pesan hanya berisi nomor notifikasi), `POST /api/push/fcm`, `GET /api/app/android/config`,
        rilis `AITodo.apk` lewat `/api/app/android/*`. **MCP** `/mcp` (JSON-RPC Streamable HTTP, 13 tool: todo, pengingat,
        catatan, `send_to_devices`; tanpa hapus; scope read / read write) + **OAuth 2.1** (metadata, DCR, PKCE S256,
        persetujuan `/izinkan`, refresh dirotasi). Token MCP manual dari web; sesi `mcp` ditolak di `/api/`. Tes:
        `mcp_test.go`, `fcm_test.go`
      - **Web**: halaman **Kiriman** (`/kiriman`, desktop di menu samping; HP dari Pengaturan), notifikasi kiriman di PWA
        punya tombol Salin → halaman Kiriman dengan tombol Salin besar; halaman izin OAuth `/izinkan`; Pengaturan →
        **Integrasi AI lain (MCP)** (URL, buat token + perintah `claude mcp add`), sesi AI tampil di Perangkat
      - **Mac**: kiriman dari perangkat lain → notifikasi dengan tombol **Salin** (klik notifikasi juga menyalin);
        klik kanan ikon → "Kirim clipboard ke HP", menu baris todo & catatan → "Kirim ke HP". Tes klien diperluas
      - **Android** (`android/`, Kotlin + Compose): login token perangkat (Keystore), tab Asisten | Todo | Pengingat |
        Catatan | Kiriman, geser kanan/kiri, picker tanggal & jam, notifikasi dengan **Salin / Selesai / Tunda** langsung
        dari notifikasi, FCM (tanpa google-services.json) atau koneksi langsung, Bagikan → AI Todo, pembaruan APK lewat
        server. CI: job `android` di `mac.yml` + rilis gabungan
      - **Unduh APK dari web**: `GET /unduh/AITodo.apk` (navigasi browser, wajib login → belum login diarahkan ke masuk
        lalu `/aplikasi`); halaman masuk menawarkan aplikasi (browser Android), spanduk "Pasang aplikasi Android" di
        dashboard (browser Android, bisa ditutup), bagian Aplikasi Android di Pengaturan, halaman `/aplikasi`
- [ ] Pemilik: isi `PUBLIC_URL` (sudah) lalu sambungkan Claude → Settings → Connectors → `https://DOMAIN/mcp`
- [x] Pemilik: buat kunci tanda tangan Android + secret `ANDROID_KEYSTORE_*` (ANDROID.md §3) supaya rilis berisi AITodo.apk
- [x] CI: job `android` gagal di `android-actions/setup-android@v3` (memasang paket lama "tools" yang sudah dihapus) →
      pakai Android SDK bawaan runner. Rilis v0.22.0 tertunda karena itu (tag belum ada), terbit setelah perbaikan di-merge
- [ ] Pemilik (opsional): proyek Firebase + `FCM_*` di `.env` (ANDROID.md §2); tanpa ini Android memakai koneksi langsung
- [ ] Uji manual di HP Android sungguhan: login, pengingat → Tunda, todo → Selesai / Salin,
      Bagikan → AI Todo, mode FCM & koneksi langsung, mode gelap

## v0.22.1 — menu tab Android di atas

- [x] Android: menu bawah (`NavigationBar`) diganti segmented control di atas gaya Mac (`TabSegments`), judul besar
      di bawahnya tetap mengecil saat digulir

## v0.23.0 — Kiriman dihapus; Android: cari, kelompok, menu ikon, geser sampai mentok

- [x] **Kiriman antarperangkat dihapus** (fitur proyek lain, PasteLAN — keputusan pemilik): server `/api/clips` +
      tabel `clips` (di-`DROP`), tool MCP `send_to_devices`, web `/kiriman`, Mac (notifikasi Salin kiriman, "Kirim
      clipboard ke HP", "Kirim ke HP", polling kotak masuk), Android (tab Kiriman, Bagikan → kirim ke perangkat lain,
      kanal notifikasi "Kiriman" dihapus). Kotak masuk notifikasi + FCM tetap (dipakai pengingat & tenggat di Android)
- [x] Android: menu atas ikon saja (tombol terpilih bergeser), **cari** di Todo / Pengingat / Catatan (`SearchField` +
      `TextSearch`), geser baru jalan kalau hampir mentok (`SwipeRow` sendiri, 85%, getar), **kelompokkan** Tanpa / Hari /
      Kategori per tab (Pengaturan → Tampilan, bawaan tanpa), hapus riwayat chat + pilih model AI (Pengaturan → Asisten).
      Tes `ListToolsTest`
- [x] Gaya antarmuka mengikuti aplikasi Muse — dikerjakan di 0.23.1 dari screenshot pemilik
- [ ] Cek tampilan di HP sungguhan (layar 360dp: 4 ikon di atas, kolom cari, geser sampai mentok)

## v0.23.1 — getaran saat geser, gaya Muse & perbaikan chat (Android)

- [x] Geser cukup lewat 55% (`SWIPE_COMMIT`, sebelumnya 85%); kibasan cepat tetap tidak dihitung. Getaran: tik saat mulai
      digeser (20%), getar batas di 55%, tik saat batal (balik di bawah 45%, `SWIPE_RELEASE`), getar konfirmasi saat aksi jalan
- [x] Gaya **Muse** (dari screenshot pemilik): latar abu muda, kartu putih membulat berkelompok untuk daftar & Pengaturan,
      tombol bulat (⚙ di samping menu ikon, kembali, hapus chat), judul Pengaturan di tengah, kolom cari & pesan berbentuk pil;
      warna bar tidak berubah lagi saat judul mengecil
- [x] Bug chat: pesan yang dikirim langsung tampil (sementara, diganti pesan server; gagal = teks kembali ke kotak pesan),
      tiga titik "mengetik" selama menunggu; jawaban asisten tetap teks langsung tanpa gelembung
- [ ] Rasakan di HP sungguhan (kekuatan getar tergantung HP; getaran sistem harus aktif) & cek tampilan gaya Muse (terang & gelap)

## v0.35.0 — ↻ di Android, format nama owner, info tenggat/dibuat/lama berjalan di detail Meegle

- [x] Android: tombol ↻ di header tab Todo (`MainModel.resync`): muat ulang semua data + minta Mac sinkron Meegle
      (`POST /api/integrations/meegle/request-sync` → pref `meegleSyncRequest` + long-poll; Mac melihat nilai baru lalu
      `syncMeegle(force: true)`). Mac sudah punya ↻ / ⌘R di header (sekalian sinkron Meegle); web: tombol "Sinkronkan sekarang"
- [x] ↻ bisa diatur (disimpan lokal per perangkat, bawaan nyala): Mac → Pengaturan → Umum "Tombol ↻ di header" &
      "↻ sekalian sinkron Meegle" (`LocalPrefs.showResyncButton` / `resyncMeegle`); Android → Tampilan "Tombol ↻ di tab Todo" &
      Integrasi Meegle "↻ sekalian sinkron Meegle" (`Prefs.showRefresh` / `refreshMeegle`)
- [x] Nama owner di judul: lengkap / depan / belakang / inisial (`core.OwnerName`, "Mohammad Zulkifli Katili" → "MZK")
- [x] Blok info di detail todo bisa diatur (pref `meegleInfo`, `core.InfoFormat` / `core.RenderInfo`): tautan, prioritas, state,
      node owner, **tenggat** (kalau ada), **tanggal dibuat** (`create_time` dari `workitem get`), **lama berjalan** (sejak dibuat,
      mis. "1 bulan 2 hari") — centang & urutan di web, Mac (Pengaturan → Umum → Info di detail Meegle) & Android;
      format berubah → judul & detail langsung disusun ulang (`core.RerenderExternal`, catatan di luar blok tetap)
- [x] Tes: Go (OwnerName, Elapsed, RenderInfo, endpoint), Swift ClientCheck, Android ParseTest + UiTest (screenshot `11-pengaturan-meegle-info`)
- [ ] Cek di Mac & HP sungguhan: ↻ di Android → todo Meegle baru masuk setelah Mac selesai sinkron

## v0.34.0 — format judul todo Meegle bisa diatur (web, Mac, Android)

- [x] Pref `meegleTitle` (`core.TitleFormat`: `parts` [{part, show}] berurutan — priority, state, owner, id, type, project;
      `owner` full/first; `hideSelf`), bawaan = `[priority][state][owner]`; disimpan `meegle_title`, dinormalkan server
- [x] Bagian judul terakhir disimpan per link (`external_links.parts`, `core.ExternalParts`) → format diubah = semua judul todo
      Meegle langsung disusun ulang (`core.RetitleExternal`), tanpa menunggu sinkron Mac
- [x] "Saya sendiri" dari `meegle user me` (dikirim Mac saat sinkron, `meegle.ParseSelf`, setting `meegle_self`) untuk
      "Sembunyikan owner kalau itu saya"
- [x] Web: Pengaturan → Integrasi Meegle → `MeegleTitleFormat.vue` (centang + seret ≡ pointer events, ↑/↓ papan ketik, pratinjau)
- [x] Mac: Pengaturan → Umum → Format judul Meegle → Atur… (`MeegleTitleEditor`: NSAlert + NSTableView seret baris, klik kanan
      Naikkan/Turunkan, Bawaan); model `MeegleTitle` di Client.swift
- [x] Android: Pengaturan → Integrasi Meegle (baru: aktif/mati, status, format judul) — `MeegleSettings.kt`, seret ≡ dengan
      getar tiap pindah, ketuk ≡ → Naikkan/Turunkan; model `MeegleTitle.kt`
- [x] Detail todo Meegle: info Meegle di antara `----- sync from meegle -----` dan `----- end sync -----`; hanya isi di antara
      garis yang disinkron, catatan pengguna di atas & bawah aman (`core.withInfo`, tes `TestWithInfo`); garis rusak = blok baru
      ditambah di bawah tanpa menghapus apa pun; todo format lama dipindahkan otomatis
- [ ] Pemilik: coba di akun asli

## v0.33.0 — Meegle: prioritas, node owner & tautan dari `workitem get`

- [x] Satu work item muncul per node / sub-tugas → digabung jadi satu todo, state disambung
      (`[Web Frontend Development, Backend Development] …`); sebelumnya judul berganti-ganti tiap sinkron
- [x] Issue tanpa node: state dari `state_info.start_state_key_name` (mis. `[OPEN] …`); key node `node_state_key`
      (`node_state_2_<id>` → `activeStateId=state_2`)
- [x] Prioritas, node owner & tautan tidak ada di `mywork todo` → aplikasi Mac menjalankan
      `meegle workitem get --work-item-id … --project-key … --fields '["priority"]'` per item (maks. 50, gagal satu item
      tidak menggagalkan sinkron) dan mengirim output mentahnya (`details`); server membaca `meegle.ParseDetail`:
      `work_item_fields.priority.label`, owner node yang cocok dengan baris mywork (`work_item_current_node[].owners`, lalu
      `current_status_operator`), `owned_project.simple_name` → tautan `…/spapp/story/detail/ID?activeStateId=be_dev`
- [x] Tautan tiket tidak hilang kalau `workitem get` satu item gagal / aplikasi Mac lama: server memakai tautan tersimpan
      (`external_links.url`) dan tetap menaruhnya di baris pertama blok info
- [ ] Pemilik: rilis aplikasi Mac 0.33.0 lalu cek judul `[p0][Backend Development][nama] …` di akun asli

## v0.32.0 — Meegle: state & node owner di judul dan detail

- [x] Judul todo Meegle = `[priority][state][node owner] nama` (mis. `[p0][development][kiki] payment link feature`), selalu
      disamakan tiap sinkron (prioritas/state/owner berubah → judul berubah)
- [x] Blok info di awal detail: tautan item (`?activeStateId=`), `priority: …`, `state: …`, `node owner: …` — diganti tiap sinkron,
      catatan pengguna di bawahnya utuh (`external_links.info_block`, `core.withInfo`); tool MCP menerima `info`
- [x] Pembanding per field (tidak lagi bergantung `updated_at`) — impor tanpa perubahan tetap tidak menyentuh todo
- [x] Pemilik: dicek dengan akun Meegle asli → state terbaca, prioritas & owner tidak ada di `mywork todo` (lihat v0.32.1)

## v0.31.0 — impor Meegle lewat MCP (Opsi 1)

- [x] Tabel `external_links` + `core.UpsertExternalTodo` (idempoten, pemilik field: judul & tenggat = Meegle, sisanya pengguna;
      selesai di Meegle → todo selesai; todo dihapus → tidak diimpor ulang) + tes `external_test.go`
- [x] Tool MCP `sync_external_todos` (maks. 100 item, hanya bila pengguna mengaktifkan pref `meegle`)
- [x] `GET /api/todos` → `external: [{provider, key, url}]`; web: label "Meegle KEY" (klik = buka) + "Buka di Meegle" di
      lembar ubah; Pengaturan → Integrasi Meegle (sakelar + contoh perintah)
- [x] Mac: Pengaturan → Umum → "Impor dari Meegle", label di baris todo, klik kanan → Buka di Meegle
- [x] Panduan `docs/INTEGRASI.md` (meegle-cli + MCP)
- [x] **Sinkron otomatis dari Mac** tanpa AI: aplikasi Mac menjalankan `meegle mywork todo` (login session meegle-cli) saat
      terhubung, tiap 15 menit, ↻ / ⌘R / tombol Sinkronkan → `POST /api/integrations/meegle/sync` (output mentah, dibaca toleran
      di `internal/meegle`; format asing → 422 berisi nama field saja). Status terakhir di Pengaturan Mac & web
- [ ] Pemilik: coba di Mac dengan akun Meegle asli — kalau muncul "format output meegle-cli tidak dikenali", kirim daftar
      field dari log server (`meegle: … field: …`) supaya pembacanya disesuaikan
- [ ] Pemilik: coba juga alur lewat AI (Claude Code + meegle-cli + token MCP baca & tulis)
- [ ] Berikutnya: impor otomatis di server (OpenAPI Meegle), sinkron status dua arah, Lark Tasks, label di Android

## v0.30.0 — perintah /clear di chat

- [x] Ketik `/clear` di kotak pesan chat (web, Mac, Android) = hapus semua pesan; tidak dikirim ke asisten, tetap lewat
      konfirmasi yang sama dengan tombol hapus riwayat
- [x] Tes `ChatCommand.isClear` di `Tests/ClientCheck`
- [x] Bug web (pengguna & admin) muat ulang terus: `update.js` memuat ulang otomatis setiap ada service worker baru yang
      menunggu; kalau SW itu tidak mau aktif, tiap muat ulang menemukannya lagi → loop. Sekarang maks. sekali per 2 menit per
      tab (`AUTO_GUARD_MS`, sessionStorage), sisanya pesan + tombol Perbarui. Diuji dengan Playwright (SW dibuat macet)
- [x] Admin → WhatsApp: buat session baru di WAHA Core (hanya boleh "default") dulu jadi 502 tanpa penjelasan → sekarang 422
      + pesan jelas (pilih "default" lalu Pakai, atau WAHA Plus); kartu QR hanya dibuka kalau session benar-benar dibuat;
      error ambil QR ditampilkan (`qrError`); QR diminta `?format=image`
- [ ] Pemilik: pastikan pesan error 502 yang muncul di produksi (kalau bukan soal WAHA Core, kirim teksnya)

## v0.29.0 — admin → WhatsApp → Akses pengguna

- [x] Tab **Akses pengguna** di admin → WhatsApp: Semua pengguna | Pengguna terpilih (daftar akun + cari, pilih semua /
      kosongkan), berlaku langsung tanpa restart, tersimpan (`wa_access` + `wa_users`), "Kembali ke .env" (`WAHA_USERS`)
- [x] Pengguna yang dicabut: bagian WhatsApp hilang dari pengaturannya, pesan berhenti, nomor tetap tersimpan
- [x] Tes `TestAdminWhatsAppAccess` (dari .env → admin, restart, semua, daftar kosong, kembali ke .env, bukan admin)

## v0.28.0 — admin → WhatsApp: session pengirim, scan QR, kirim tes, log pesan

- [x] Admin → WhatsApp (`/admin/whatsapp`): status koneksi WAHA, statistik 7 hari, daftar session + status/nomor, pilih
      session pengirim (menimpa `WAHA_SESSION`), buat session baru + scan QR (dimuat ulang tiap 5 detik), kirim tes
- [x] Session milik katilidev hanya bisa dipilih; stop/restart/logout/hapus hanya session buatan AI Todo (403 selain itu)
- [x] Log pesan `wa_messages` (pagi/malam/pengingat/tes pengguna/tes admin): status, error, session, nomor tersamar,
      tanpa isi pesan; filter, hapus terpilih/kosongkan, otomatis dihapus setelah 30 hari
- [ ] Cek di VPS: daftar session katilidev tampil, buat session `aitodo` + scan QR, pindah session, log terisi

## v0.27.0 — Mac: kelompok bisa dilipat

- [x] Popover Mac: judul kelompok di tab Todo, Pengingat (Semua) & Catatan bisa diklik untuk buka/tutup (⌄ / ›), sama dengan
      Android; Pengaturan → Umum → "Kelompok bisa dilipat" (bawaan mati); yang dilipat diingat; saat mencari semua terbuka
- [x] Logika `GroupFolding` (Client.swift) diuji di ClientCheck
- [ ] Cek di Mac sungguhan: klik judul, kursor tangan, VoiceOver, terang & gelap

## v0.26.0 — pengaturan WhatsApp di Android & Mac, cari membuka kelompok terlipat

- [x] Android: Pengaturan → WhatsApp (nomor tujuan, jam pagi/malam lewat `TimeDialog`, pengingat, Kirim tes)
- [x] Mac: Pengaturan → tab **WhatsApp** (`WhatsAppPage`: nomor dipisah koma, `NSDatePicker` jam + switch, pengingat, Kirim tes)
- [x] Android: saat mencari, kelompok yang dilipat ikut terbuka (hasil langsung terlihat); dikosongkan → terlipat lagi
- [x] Tes: UiTest (`whatsAppSettings`, cari di kelompok terlipat), ParseTest, ServerIntegrationTest, Swift ClientCheck
- [ ] Cek di Mac sungguhan: tab WhatsApp (tata letak, picker jam, Simpan & Kirim tes)

## v0.25.0 — kelompok bisa dilipat (Android), chat mengalir (Mac & Android), notifikasi WhatsApp

- [x] Android: Pengaturan → Tampilan → switch **Kelompok bisa dilipat** (bawaan mati). Nyala: ketuk judul kelompok di Todo,
      Pengingat, Catatan untuk buka/tutup (panah ⌄ / ›, label aksesibilitas); kelompok yang dilipat diingat per tab
- [x] UiTest `collapsibleGroups` (mati = tanpa aksi ketuk; nyala = lipat/buka, diingat) + screenshot `8-kelompok-dilipat`
- [ ] Cek di HP sungguhan: lipat/buka kelompok, terang & gelap
- [x] Chat mengalir (pola tiara-monolith): `POST /api/chat/stream` (SSE `user` / `delta` / `reset` / `done` / `error`),
      server minta model `stream: true` (`ai.ChatStream`, fallback JSON biasa) & meneruskan isi `"reply"` kata per kata
      (`replyExtractor`); Mac & Android: "berpikir/mengetik" hanya sampai teks pertama, lalu teks + kursor ▍ berkedip;
      klien jatuh ke `POST /api/chat` di server lama. Tes: Go (stream, extractor, endpoint), Swift ClientCheck, Android
- [ ] Cek dengan model asli (OpenRouter/kenari/agnes): potongan datang bertahap lewat proxy VPS (nginx `X-Accel-Buffering: no`)
- [ ] Web (`/chat`) belum memakai stream
- [x] Notifikasi WhatsApp lewat WAHA (`internal/whatsapp`): pesan rutin pagi 09:00 (todo belum selesai per kategori)
      & malam 21:00 (review: selesai vs belum), setiap pengingat, beberapa nomor tujuan (maks. 5) — semua diatur di
      web → Pengaturan → WhatsApp (+ Kirim tes); tautan ke `PUBLIC_URL`. Memakai WAHA katilidev di VM yang sama
      (`docker-compose.waha.yml`, blok `waha` di `docker-compose.yml` dikomentari), `WAHA_USERS` membatasi pengguna
- [ ] Pemilik: isi `COMPOSE_FILE`, `WAHA_BASE_URL`, `WAHA_API_KEY`, `WAHA_USERS` di `.env` VPS (DEPLOY.md §4b), lalu Kirim tes
- [x] Pengaturan WhatsApp di aplikasi Mac & Android (0.26.0)

## v0.24.0 — menu hamburger gaya Claude (Android)

- [x] Android: menu bawaan jadi **hamburger** (≡ → laci samping seperti aplikasi Claude: nama aplikasi, menu pil, profil + ⚙
      di bawah); bisa diganti di Pengaturan → Tampilan → Menu: Hamburger | Atas (segmented ikon, gaya lama) | Bawah (NavigationBar)
- [x] UiTest: screenshot laci terbuka (`5-menu`), gaya Atas & Bawah
- [ ] Cek di HP sungguhan: buka/tutup laci (≡, ketuk luar, tombol kembali), terang & gelap

## v0.36.0 — klik = pratinjau (Mac & Android) · 0.36.1: lembar Android 70% layar

- [x] Android: ketuk baris todo / pengingat / catatan = pratinjau (`PreviewSheet`: judul, meta, detail lengkap + link,
      Salin / Selesai·Jeda / Ubah) — bukan langsung form ubah; tekan lama tetap menu (Ubah… langsung);
      lembar selalu setinggi 70% layar (isi menggulir, tombol tetap di bawah)
- [x] Mac popover: klik teks = pratinjau `DetailPreview` (Salin & Ubah…), ⌥-klik = langsung salin, klik dua kali = ubah;
      berlaku untuk todo, pengingat, catatan
- [x] Item yang sudah selesai (todo Selesai, pengingat selesai/dijeda) tetap bisa diklik untuk pratinjau (todo selesai: tombol Buka lagi)
- [x] UiTest `tapOpensPreview`
- [ ] Cek di Mac sungguhan (AppKit hanya dikompilasi workflow mac.yml) & di HP

## v0.37.0 — Android: urutan selesai & lembar pratinjau bisa ditarik

- [x] Todo Selesai & pengingat "Selesai & jeda" urut terakhir diselesaikan dulu (`completedAt` / `updatedAt`), juga per
      kelompok; kelompok Hari = hari diselesaikan; baris todo selesai menampilkan "Selesai <waktu>"
- [x] Lembar pratinjau: tarik pegangan ke atas = menempel ke atas layar (magnet), tarik ke bawah = tutup
- [x] UiTest `previewHandleDrag`, `doneSortedByCompletion`
- [ ] Cek rasa tarikan di HP sungguhan

## v0.38.0 — urutan kelompok kategori (Mac & Android)

- [x] Mac popover, tab Todo menurut Kategori: tahan ⌃ → judul kelompok dapat pegangan ≡, seret = pindah seluruh kelompok;
      klik kanan judul → Urutkan kelompok (Paling atas/Naikkan/Turunkan/Paling bawah/Urutan bawaan (abjad));
      disimpan lokal `LocalPrefs.todoGroupOrder`, logika `ManualOrder` (kini generik) di Client.swift + tes ClientCheck
- [x] Android, tab Todo / Pengingat / Catatan menurut Kategori: tekan lama judul kelompok (getar) → menu yang sama;
      disimpan lokal `Prefs.groupOrder(tab)`, logika `GroupOrder` di Common.kt + ListToolsTest & UiTest `reorderGroups`
- [ ] Cek di Mac sungguhan (seret judul kelompok) & di HP
- [x] Android: urutan manual todo & pengingat — tekan lama → Urutkan = mode urutkan (pegangan ≡, geser mati, bar Tutup),
      seret ≡ di dalam kelompok + menu pindah; disimpan lokal `Prefs.itemOrder` (pemilik setuju, lokal seperti Mac);
      UiTest `sortTodos`, `dragTodoHandle`, ListToolsTest `itemOrderAndDrag`
- [ ] Cek rasa seret ≡ di HP sungguhan (getar, gulir otomatis belum ada saat diseret ke ujung layar)

## v0.39.0 — tombol "Lihat" di kartu aksi chat & urutan terbaru dibuat

- [x] Server: item kartu aksi untuk `todo.create` / `reminder.create` / `note.create` membawa `kind` + `id` (tes assistant)
- [x] Web: tombol Lihat per item (kartu sudah dijalankan) → `/todo|/pengingat|/catatan?lihat=ID` (`src/reveal.js`): filter
      yang memuatnya dipilih, detail dibuka, baris digulir & disorot
- [x] Mac: tautan Lihat di bawah jawaban asisten → tab Todo / Pengingat / Catatan, filter yang memuatnya, `DetailPreview`
- [x] Android: TextButton Lihat di BatchCard → `MainModel.openCreated` → pindah tab & `PreviewSheet`
- [x] Urutan bawaan todo / pengingat / catatan = paling terakhir dibuat di atas (id menurun) di ketiga klien; kelompok
      Hari tetap urut tanggal, catatan disematkan tetap di atas, daftar Selesai tetap urut terakhir diselesaikan
- [x] Android: gaya menu ke-4 **Datar** (Pengaturan → Tampilan → Menu) = bar tab seperti web HP (ikon + label, Pengaturan
      di ujung); pemilih gaya menu jadi chip (4 label tidak muat di segmented control); UiTest `navStylePicker` & screenshot 6b
- [x] Android: gaya menu ke-5 **Penuh** = Datar tanpa margin (selebar layar, tanpa sudut membulat; tab terpilih tetap kotak membulat; ikon saja, jarak tipis atas-bawah); screenshot 6c
- [x] Android: switch "Nama tab di menu" untuk Datar & Penuh (ikon saja / ikon + nama, diingat per gaya); screenshot 6d
- [x] Android: tanpa judul halaman di semua gaya menu, konten rata atas; Datar & Penuh: ↻ di samping filter Todo, hapus
      chat di samping kotak pesan, strip Offline; screenshot 6e/6f
- [ ] Cek di Mac sungguhan & HP

## v0.40.0 — Android: geser kiri/kanan untuk pindah tab

- [x] Geser di badan halaman = pindah tab seperti pager (jari ke kiri = tab berikutnya Asisten → Todo → Pengingat →
      Catatan, jari ke kanan = sebelumnya, tidak memutar); ≥25% lebar layar atau kibasan cepat, tik getar (`swipeTabs`)
- [x] Geseran yang dipakai anak (baris `SwipeRow`, carousel chip, kolom teks, gulir vertikal) tetap milik anak
- [x] UiTest `swipeBetweenTabs` + screenshot 8 (di tengah geseran)
- [ ] Cek di HP

## v0.41.0 — Android: halaman ikut bergerak saat geser tab & bisa diatur

- [x] Halaman ikut bergerak mengikuti jari (`HorizontalPager`, tab sebelah tampil di samping, menempel di ≥25%); ketuk
      menu = halaman bergeser ke tab itu (280 ms)
- [x] Pengaturan → Tampilan: switch "Geser untuk pindah tab" (bawaan nyala, `Prefs.swipeTabs`) + "Jarak geser"
      Pendek 15% / Sedang 25% (bawaan) / Jauh 40% (`SwipeReach`, `Prefs.swipeReach`); UiTest `swipeTabsSetting`, screenshot 13

## v0.42.0 — Mac: jendela edit besar (todo, catatan, pengingat)

- [x] Tombol ⤢ "Buka di jendela besar" di kartu ubah / isian lengkap popover (todo, catatan, pengingat baru); isian yang
      sudah diketik ikut terbawa, kartu di popover ditutup
- [x] `EditorWindow`: jendela terpisah yang bisa diubah ukurannya (ukuran & posisi diingat), satu jendela sekaligus,
      tutup = Batal; Hapus… dikonfirmasi
- [x] `TextArea` (NSTextView + gulir) untuk detail todo / isi catatan / pesan pengingat: ↩ = baris baru, undo, ⌘F,
      teks polos tanpa koreksi otomatis (`--resume`, link & kode tidak berubah), ikut membesar bersama jendela
- [x] Lembar Pengaturan → Todo & Pengingat ikut memakai `TextArea` dan bisa diperbesar; Simpan = ⌘↩ (↩ di judul tetap menyimpan)
- [ ] Cek di Mac

## v0.42.1 — Meegle: item yang masih punya node belum selesai tidak masuk Selesai

- [x] Halaman `mywork todo --action done` = node milik pengguna yang selesai, bukan work item-nya. Dulu halaman done menimpa
      halaman todo, jadi item multi-node (mis. satu node selesai, "Tech Review, Tech Design" masih jalan) pindah ke Selesai
      tiap sinkron. Sekarang item yang masih ada di halaman todo tetap terbuka (`integrations.go`) + tes
- [ ] Pemilik: buka lagi sekali todo yang terlanjur selesai (sinkron tidak pernah membuka lagi todo — keputusan lama)

## v0.42.2 — Android: daftar Todo, Pengingat & Catatan bisa digulir lagi

- [x] Sejak judul besar dihapus, gaya menu selain Hamburger masih memakai `exitUntilCollapsedScrollBehavior` tanpa top bar
      yang memasang batas tingginya, jadi gulir ke bawah ditelan Scaffold. Semua gaya sekarang `pinnedScrollBehavior`
- [ ] Cek di HP

## v0.43.0 — Android: geser baris untuk aksi bisa dimatikan per tab

- [x] Pengaturan → Tampilan → "Geser baris untuk aksi": switch Todo / Pengingat / Catatan (bawaan nyala, `Prefs.swipeRows(tab)`).
      Mati = `SwipeRow(enabled = false)`: baris tidak bisa digeser, geserannya jatuh ke geser pindah tab + tes `swipeRowsSetting`
- [ ] Cek di HP

## v0.44.0 — WhatsApp: kirim notifikasi ke grup

- [x] Pengguna menambah grup tujuan (maks. 3) dengan **menempel tautan undangan** (`POST /api/whatsapp/groups`): nomor pengirim
      bergabung lewat WAHA (`groups/join-info` → `groups/join`, dilewati kalau sudah anggota), grup + nama disimpan di
      `wa_groups` pengguna (JSON). Hapus = `PUT /me/prefs` `waGroups` (hanya boleh menyisakan, tidak menambah ID)
- [x] Panduan "Cara menambah grup" di web (`<details>`), Android (tombol buka/tutup) & Mac (tombol ? → NSAlert, `WhatsAppGroupGuide`)
- [x] Isi todo di grup **bawaannya disembunyikan** (hanya jumlah + tautan), bisa dinyalakan pengguna (`waGroupContent`);
      "sembunyikan isi" tetap menang. Nomor & grup dikirim terpisah bila isinya beda
- [x] Admin → WhatsApp → Akses pengguna: saklar Grup nyala/mati (`wa_groups_off`, `PUT /api/admin/whatsapp/groups`)
- [x] Tes pengguna ikut ke grup; log pesan menyamarkan ID grup (`grup •••901`) + tes server, Android, klien Swift
- [x] Admin → WhatsApp → Koneksi: versi WAHA (`/api/server/version`, WAHA lama `/api/version`) + tanda "Lama" sebelum 2026.6.1;
      pesan penolakan session tidak lagi menyuruh beli Plus (sejak 2026.6.1 banyak session gratis)
- [x] WAHA di VPS = 2026.9.1 engine GOWS (banyak session gratis); daftar grup GOWS (`JID` / `Name`) ikut terbaca
- [ ] Cek dengan WAHA asli (bentuk balasan join / join-info GOWS) & di HP / Mac

## Berikutnya


- [x] 0.11.0: pembaruan aplikasi Mac lewat server (`/api/app/mac/*`, token GitHub read-only di `.env`) — repo private tetap bisa update
- [ ] Pemilik: isi `GITHUB_RELEASE_TOKEN` di `.env` VPS, lalu pasang AITodo 0.11.0 manual sekali
- [x] Deploy otomatis tanpa kredensial GitHub di VPS: kode dikirim sebagai git bundle lewat SSH (repo private tetap bisa deploy)
- [x] 0.10.1: pesan gagal cek pembaruan menyebut penyebab sebenarnya (404 repo privat / batas akses / jaringan)
- [x] 0.10.1: halaman Pengaturan (Umum, Akun, Tentang) bisa digulir; switch & tombol rata kanan
- [ ] Pemilik: pembaruan otomatis butuh rilis yang bisa dibaca tanpa login (repo publik, atau rilis di repo publik terpisah)
- [x] Deploy otomatis ke VPS (backup, health check, rollback) — `CICD.md`, diuji dengan docker tiruan
- [ ] Pemilik: isi secret SSH_* (CICD.md B1) setelah server pertama kali dipasang
- [ ] Uji dengan API key asli & pilih model default terbaik
- [ ] Todo berulang, sub-tugas, rangkuman otomatis ingatan

## v0.44.1 — WhatsApp: perbaikan "HTTP 502" saat scan QR session baru (GOWS)

- [x] Data session WAHA dibaca longgar (`Session.UnmarshalJSON`): GOWS mengirim `engine` sebagai objek & `me.id` bisa objek →
      dulu "balasan WAHA tidak dikenali" + tes `TestSessionLooseJSON`
- [x] Error WAHA dibalas 424 (bukan 502) supaya isinya tidak diganti halaman error Cloudflare / nginx; web menjelaskan
      502/503/504 tanpa isi = dijawab proxy
- [ ] Cek di VPS: Admin → WhatsApp → session `aitodo` → QR tampil
