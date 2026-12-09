# AGENTS.md

Panduan untuk agen AI (Claude Code, dsb.) di repo ini.

## Proyek

AI Todo: server Go + SQLite (`server/`), PWA Vue 3 (`web/`, hasil build ditanam ke
`server/internal/webui/dist`), aplikasi menu bar Mac (`Sources/AITodo/`), aplikasi Android Kotlin + Compose
(`android/`, lihat [`ANDROID.md`](ANDROID.md)), server MCP untuk AI lain (`/mcp`, lihat [`docs/MCP.md`](docs/MCP.md)).
Rancangan: `docs/PRD.md`.
Perbarui `_todo/00-tracker.md` setiap tahapan selesai.

**Agen yang memasang / memperbarui server di VPS: ikuti [`DEPLOY.md`](DEPLOY.md)** (termasuk aturan
keamanannya di §0 dan titik "tanya pemilik"). Auto deploy dari GitHub Actions: [`CICD.md`](CICD.md)
(`scripts/deploy.sh` — backup, health check, rollback otomatis; jangan hapus langkah-langkah itu).

## Cek sebelum commit

```bash
cd server && gofmt -l . && go vet ./... && go test -race ./...
cd web && npm run build
./scripts/test-client.sh          # klien Swift ⇄ server Go (butuh swiftc; jalan di Linux juga)
swiftc -parse Sources/AITodo/*.swift   # di Linux: cek sintaks bagian AppKit
cd android && ./gradlew testDebugUnitTest assembleDebug   # butuh Android SDK (local.properties: sdk.dir=…);
                                  # UiTest (Robolectric) menyimpan screenshot tiap tab di android/app/build/screenshots/
./scripts/test-android.sh         # klien Android ⇄ server Go asli
```

Tidak ada Mac di lingkungan agen cloud: bagian AppKit (`main.swift`) baru benar-benar dikompilasi
oleh workflow `.github/workflows/mac.yml` (macOS). `Client.swift` wajib tetap **hanya Foundation**
supaya bisa diuji di Linux.

## Prinsip desain: gaya Apple

Semua tampilan (aplikasi Mac & web) mengikuti gaya desain Apple (Human Interface Guidelines):
**simpel, intuitif, rapi**.

- **Simpel**: satu layar = satu tujuan utama. Tampilan bawaan menampilkan yang paling sering dipakai
  (mis. todo hari ini); detail lain ada satu klik di belakang (filter, tab, menu), bukan ditumpuk.
- **Intuitif**: pakai kontrol bawaan sistem (`NSSegmentedControl`, `NSPopUpButton`, `NSSwitch`, SF
  Symbols, `NSAlert`) dan pola yang sudah dikenal pengguna macOS / Pengingat (Reminders). Label pendek
  berbahasa Indonesia, tooltip & label aksesibilitas untuk tombol ikon. Aksi yang menghapus selalu
  dikonfirmasi.
- **Rapi**: jarak & margin konsisten (`PopoverController.inset`, kelipatan 4), warna sistem
  (`labelColor`, `secondaryLabelColor`, `separatorColor`) + satu aksen (`Theme.accent`), mendukung
  mode gelap. Jangan menambah warna, ukuran huruf, atau gaya tombol baru tanpa alasan.
- **Tanggal & jam selalu lewat picker**: web memakai input native `date` / `time` / `datetime-local`
  (klik di mana saja membuka picker — `web/src/pickers.js`), Mac memakai `NSDatePicker` (kalender
  `presentsCalendarOverlay`, jam `.hourMinute`). Kartu tambah cepat di tab Todo & Pengingat popover Mac:
  dropdown Kapan (Hari ini/Besok/Lusa; Todo + "Tanpa tenggat", Pengingat + "Tiap hari") + **time picker**
  (Todo: opsional lewat centang "Jam"); Pengingat juga punya pilihan **Todo terkait** (judul kosong / Kapan & jam
  yang belum diubah menyesuaikan todo itu) — dropdown hari ini disengaja pemilik, jangan diubah tanpa izin.
  Kartu tersembunyi bawaan; tampil lewat tombol ＋ di header (⌘N), Esc / ＋ lagi menutup. Tautan
  **"Isian lengkap…"** (atau ⌥-klik ＋) mengganti kartu cepat dengan form lengkap di tempat (`TodoEditor`
  todo baru / `ReminderEditor` `compact`), isian cepat ikut terbawa; Batal = kembali ke kartu cepat.
- **Jendela edit besar** (Mac): tombol ⤢ di kiri baris tombol kartu ubah / isian lengkap popover (todo, catatan,
  pengingat baru) memindahkan isian saat ini ke `EditorWindow` (todo & catatan; jendela terpisah, bisa diubah ukurannya,
  diingat, tutup = Batal) atau lembar Pengaturan → Pengingat. Kolom panjang di mode besar = `TextArea` (NSTextView,
  ↩ = baris baru, tanpa koreksi otomatis) → Simpan = ⌘↩.
- Aksi alternatif mengikuti pola macOS: tahan ⌥ untuk menampilkan aksi kedua (mis. ○ selesai → ✎
  ubah, menu Salin → Salin judul saja), selalu dengan jalan lain yang mudah ditemukan (klik dua kali, klik kanan).
- **Urutan manual** (popover Mac, tab Todo & Pengingat, bukan filter Selesai): tahan ⌃ → lingkaran jadi pegangan ≡,
  seret = pindah di dalam kelompoknya; jalan lain: klik kanan → Urutkan (Paling atas/Naikkan/Turunkan/Paling bawah/
  Urutan bawaan). Disimpan lokal (`LocalPrefs.todoOrder` / `reminderOrder`, logika `ManualOrder` di Client.swift);
  item tanpa urutan (mis. todo baru) tetap di posisi bawaannya menurut waktu.
- **Urutan kelompok kategori** (Mac: tab Todo menurut Kategori; Android: tab Todo, Pengingat & Catatan menurut Kategori):
  Mac = tahan ⌃ → judul kelompok dapat pegangan ≡, seret = pindah seluruh kelompok, jalan lain klik kanan judul → Urutkan
  kelompok; Android = tekan lama judul kelompok (getar) → menu Paling atas/Naikkan/Turunkan/Paling bawah/Urutan bawaan (abjad).
  Ketuk judul tetap = lipat (kalau aktif). Kunci = nama kategori ("" = Tanpa kategori), kategori baru tetap di posisi abjadnya;
  tidak saat mencari. Disimpan lokal per perangkat (`LocalPrefs.todoGroupOrder` + `ManualOrder`, `Prefs.groupOrder(tab)` +
  `GroupOrder`). Kelompok Hari/Waktu tidak diurutkan (selalu menurut tanggal).
- **Urutan manual baris di Android** (tab Todo & Pengingat, bukan filter Selesai / saat mencari): tekan lama baris → **Urutkan**
  = mode urutkan (bar "Seret ≡ untuk mengurutkan · Tutup"; ○ / lonceng jadi pegangan ≡, geser dimatikan). Seret ≡ = pindah di
  dalam kelompoknya (getar saat mulai & tiap bertukar tempat, `DragOrder` + `DragHandle`); jalan lain: tekan lama di mode itu →
  Paling atas/Naikkan/Turunkan/Paling bawah/Urutan bawaan (menurut waktu). Aturan sama dengan Mac (item baru tetap di posisi
  bawaannya), disimpan lokal `Prefs.itemOrder(tab)` (`MainModel.rowSort`), tidak disinkronkan.
- **Cari** (popover Mac, tab Todo & Pengingat): kolom cari selalu tampil di samping filter (satu baris), langsung
  terfokus saat popover dibuka (⌘F = fokus lagi; Esc kosongkan → Esc lagi tutup popover). Menyaring filter yang aktif;
  pencocokan `TextSearch` di Client.swift. Keputusan pemilik: jangan kembali ke tombol 🔍 di header.
- **Sinkron ulang** (popover Mac): tombol ↻ di samping ⚙ / ⌘R / klik kanan ikon menu bar → "Sinkronkan sekarang"
  (`Store.resync`). Header popover maks. 5 ikon; ikon baru = ganti/sembunyikan yang lain.
- **Pintasan papan ketik** (Mac) selalu bisa diatur di Pengaturan → Pintasan: pintasan baru = tambah ke
  `ShortcutAction` (Client.swift, dengan bawaan) lalu tangani di `PopoverController.perform` / `KeyBindings.bind`
  (tombol) / `HotKey` (global) — jangan menulis `keyEquivalent` atau mencocokkan tombol secara langsung.
- Salin todo = teks polos "Judul" + baris kosong + detail (`TodoCopy` di Mac, `web/src/copy.js`), selalu dengan
  umpan balik singkat ("Judul & detail disalin"). Di popover Mac: **klik teks = pratinjau detail** (`DetailPreview`: judul,
  meta, detail + tombol Salin & Ubah…; todo selesai → "Buka lagi"), ⌥-klik = langsung salin, ikon ○ = selesai, klik dua kali = ubah.
  Berlaku juga untuk pengingat, catatan & item yang sudah selesai (keputusan pemilik).
- **Chat mengalir** (pola tiara-monolith, Mac & Android): `POST /api/chat/stream` (Server-Sent Events: `user` → `delta`
  berulang / `reset` → `done` = hasil akhir yang sama dengan `POST /api/chat`, atau `error`). Server meminta model
  `stream: true` (`ai.ChatStream`) dan meneruskan isi `"reply"` dari JSON yang masih setengah jadi (`replyExtractor`).
  Indikator "berpikir/mengetik" hanya tampil selama belum ada teks sama sekali; setelah itu teks langsung tampil dengan
  kursor ▍ berkedip, lalu diganti jawaban akhir (`done`) beserta kartu aksinya. Klien jatuh ke `POST /api/chat` kalau
  server lama (404/405). Teks stream hanya pratinjau — kartu aksi & tambahan "Perlu konfirmasimu" baru ada di `done`.
- **Lihat dari kartu aksi chat** (web, Mac, Android): item kartu aksi untuk `todo.create` / `reminder.create` / `note.create`
  membawa `kind` + `id` (server `assistant.Item`). Selama kartu berstatus `applied` (bukan undo/tolak), tiap item itu punya
  tombol **Lihat** di samping ↶ Batalkan: pindah ke tab Todo / Pengingat / Catatan, pilih filter yang memuatnya (cari
  dikosongkan), lalu langsung buka pratinjaunya (web: `src/reveal.js` `?lihat=ID` → detail terbuka + baris disorot; Mac:
  `PopoverController.reveal` → `DetailPreview`; Android: `MainModel.openCreated` → `PreviewSheet`). Item sudah dihapus → pesan singkat.
- **Urutan bawaan daftar** (web, Mac, Android): todo, pengingat & catatan = **yang paling terakhir dibuat di atas** (id menurun),
  yang paling lama di bawah. Kelompok Hari/Waktu tetap urut tanggal (urutan itu berlaku di dalam tiap kelompok), catatan
  disematkan tetap di atas, daftar Selesai tetap urut terakhir diselesaikan. Urutan manual (Mac/Android) tetap di atas aturan ini.
- **Perintah chat** (web, Mac, Android): ketik `/clear` (huruf besar/kecil & spasi diabaikan) = hapus semua pesan, tidak
  dikirim ke asisten; tetap lewat konfirmasi yang sama dengan tombol hapus riwayat (`ChatCommand` di Client.swift,
  `isClearCommand` di Android, `send()` di `ChatView.vue`). Perintah baru = tambah di ketiganya.
- Popover Mac: tab **Chat | Todo | Pengingat | Catatan**; filter "Selesai" selalu paling ujung (✓ di sana = batalkan selesai).
  Daftar todo dikelompokkan menurut Waktu (bawaan) atau Kategori — klik kanan filter / Pengaturan → Umum.
  **Kelompok bisa dilipat** (Pengaturan → Umum, bawaan mati, sama dengan Android): klik judul kelompok di tab Todo,
  Pengingat (Semua) & Catatan untuk buka/tutup (`GroupHeader`, logika `GroupFolding` di Client.swift, diingat di
  `LocalPrefs.collapsedGroups`); saat mencari semua kelompok terbuka.
  Pengingat milik todo = ikon 🔔 di baris todo; tab Pengingat (Hari ini | Semua | Selesai) hanya pengingat tanpa
  todo, kecuali filter Semua = semua pengingat aktif per hari (termasuk milik todo); kelola lengkap di
  Pengaturan → Pengingat.
- **Catatan** (web `/catatan`, popover Mac tab ke-4 `Notes.swift`): setara todo tanpa waktu/status — judul, isi (teks/link),
  kategori, disematkan. Pola sama dengan todo (salin "Judul + isi", klik = pratinjau, klik dua kali = ubah, geser di HP);
  aksi asisten `note.*` lewat `internal/core/notes.go`. Bedakan dengan Ingatan AI (memory: fakta untuk asisten).
- **HP (web ≤760px / layar sentuh)**: menu di atas (segmented control), judul besar, tombol utama =
  ikon bulat, area ketuk ≥40px, input ≥16px (Safari tidak zoom). Aksi baris lewat **gestur geser**
  (`components/SwipeRow.vue`: kanan = aksi utama, kiri = ubah/hapus, geser penuh = langsung) — tombol
  ikon kecil hanya untuk mouse. Setiap aksi geser wajib punya jalan lain lewat ketukan (lembar ubah).
  Filter banyak opsi = carousel chip (`.carousel` + `.chip`), pilihan 2–4 opsi = `.seg`.
- Fitur baru tidak boleh membuat tampilan yang sudah ada lebih ramai: kalau perlu ruang, sembunyikan
  di balik filter/tab kecil dengan bawaan yang paling ringkas, dan ingat pilihan pengguna.

- **Android** (`android/`): Material 3 bawaan + aksen teal yang sama (`ui/Common.kt`), mode gelap. Gaya mengikuti aplikasi
  **Muse** (pilihan pemilik): latar abu sangat muda, daftar & pengaturan di **kartu putih membulat berkelompok**
  (`sectioned` / `groupedCell` / `GroupCard`, warna kartu = `surfaceContainerLowest`), tombol header bulat putih
  (`RoundIconButton`), kolom cari & kotak pesan berbentuk pil. Menu tab (Asisten | Todo | Pengingat | Catatan; tab bawaan Todo)
  punya 5 gaya (`NavStyle`, Pengaturan → Tampilan → Menu, disimpan `Prefs.navStyle`): **Hamburger (bawaan, pilihan pemilik —
  mirip aplikasi Claude di Android)** = bar ringkas ≡ (tanpa nama tab) + aksi tab di kanan, laci `AppDrawer` (nama aplikasi, menu pil, profil + ⚙
  di bawah; geser-buka dimatikan supaya tidak bentrok dengan geser baris); **Atas** = segmented control pil ikon saja
  (`TabSegments`) + aksi tab + ⚙ bulat dalam satu baris; **Datar** = bar tab gaya web HP (`FlatTabs`: jalur abu bersudut
  membulat, ikon + label, terpilih = kotak putih beraksen, Pengaturan item terakhir); Datar & Penuh punya switch **Nama tab di menu** (mati = ikon saja,
  diingat per gaya `Prefs.navLabels(style)`, bawaan Datar nyala, Penuh mati); **Penuh** = `FlatTabs(full = true)`: bar
  **ikon saja** (tiap ikon berjarak, jarak tipis atas-bawah, tinggi 48dp) tanpa margin, selebar layar, tanpa sudut membulat, latar menyambung ke status bar (item terpilih tetap kotak
  putih membulat + bayangan tipis); **Bawah** = `NavigationBar` + baris ringkas aksi tab & ⚙ di atas.
  **Tidak ada judul halaman** (Asisten/Todo/… — keputusan pemilik): konten mulai tepat di bawah menu. Datar & Penuh tanpa
  header → ↻ di samping filter tab Todo, hapus riwayat chat di samping kotak pesan (`MainModel.inlineActions`), offline = strip tipis. Tombol utama ＋ bulat. Chat: pesan pengguna =
  gelembung pil di kanan dan **langsung tampil** saat dikirim, jawaban asisten = teks langsung tanpa gelembung (keputusan
  pemilik), tiga titik "mengetik" **hanya selama belum ada teks**; jawaban mengalir kata per kata + kursor ▍ berkedip
  (`Api.chatStream`, lihat "Chat mengalir" di bawah). Aksi baris =
  geser (kanan = aksi utama, kiri = hapus dikonfirmasi) yang **baru jalan kalau digeser lewat 55%** (`SWIPE_COMMIT`;
  kibasan cepat tidak dihitung) dengan getaran sebagai penanda: tik saat mulai digeser, getar batas di 55%, tik saat batal
  (balik di bawah 45%, `SWIPE_RELEASE`), getar konfirmasi saat aksi jalan + jalan lain lewat ketuk / tekan lama. Geser baris bisa dimatikan per tab (Todo / Pengingat /
  Catatan) di Pengaturan → Tampilan → "Geser baris untuk aksi" (bawaan nyala, `Prefs.swipeRows(tab)`; mati = geserannya jatuh ke
  geser pindah tab). **Geser kiri/kanan
  di badan halaman = pindah tab** (`HorizontalPager` di MainScreen, pager = satu-satunya sumber tab terpilih): halaman ikut
  bergerak mengikuti jari dengan tab sebelah tampil di sampingnya, lalu menempel ke tab terdekat (≥25% lebar / kibasan cepat,
  tik getar saat lewat tengah); jari ke kiri = tab berikutnya, tidak memutar. Bisa dimatikan & diatur jaraknya di Pengaturan →
  Tampilan ("Geser untuk pindah tab" bawaan nyala, "Jarak geser" Pendek 15% / Sedang 25% bawaan / Jauh 40% — `SwipeReach`,
  disimpan lokal `Prefs.swipeTabs` / `swipeReach`). Hanya kalau geseran tidak dipakai anak (baris
  `SwipeRow`, kolom teks menang lebih dulu). Ketuk menu = halaman bergeser ke tab itu. **Ketuk baris = pratinjau dulu** (`PreviewSheet`:
  judul, meta, detail lengkap bisa dipilih + link, tombol Salin / Selesai·Jeda / Ubah; **tinggi awal selalu 70% layar** walau isinya
  sedikit — isi menggulir, tombol menempel di bawah; pegangan atas ditarik ke atas = "magnet" menempel ke ujung atas layar,
  ditarik ke bawah = tutup), bukan langsung form ubah — juga untuk item yang sudah selesai (keputusan pemilik).
  **Daftar selesai** (todo Selesai, pengingat Selesai & jeda) selalu urut **terakhir diselesaikan dulu** (`completedAt` /
  `updatedAt`), juga di dalam tiap kelompok; kelompok Hari di sana = hari diselesaikan. Tab Todo, Pengingat,
  Catatan: kolom **cari** pil (`SearchField`, pencocokan `TextSearch` sama dengan Mac) selalu tampil di bawah filter;
  **kelompokkan** Tanpa (bawaan) / Hari / Kategori per tab di Pengaturan → Tampilan (`Grouping`, `sections`); switch
  **Kelompok bisa dilipat** (bawaan mati, `Prefs.collapsibleGroups`): mati = judul kelompok biasa tanpa buka/tutup, nyala =
  ketuk judul untuk lipat (`Folding` / `MainModel.folding`, diingat di `Prefs.collapsedGroups`); saat mencari semua kelompok
  terbuka (hasil langsung terlihat), kosongkan cari = terlipat lagi. Pengaturan → **WhatsApp** (hanya bila aktif di server). Tab
  Asisten: hapus riwayat chat (ikon di header / di samping kotak pesan untuk Datar & Penuh, dikonfirmasi); model AI bawaan dipilih di Pengaturan → Asisten. Tanggal & jam lewat
  `DateDialog` / `TimeDialog`. Notifikasi dari kotak masuk server dengan tombol Salin / Selesai / Tunda
  (`Notifier.kt`, `ActionReceiver.kt`) — jangan membuat jadwal notifikasi sendiri di HP.
- **Integrasi Meegle** ([`docs/INTEGRASI.md`](docs/INTEGRASI.md)): impor **satu arah** work item → todo dengan login session
  `meegle-cli` pengguna — otomatis dari aplikasi Mac (`MeegleCLI` + `Store.syncMeegle`: saat terhubung, tiap 15 menit, ↻ →
  `POST /api/integrations/meegle/sync`, output CLI mentah dibaca server di `internal/meegle`) atau lewat tool MCP
  `sync_external_todos`. Server tidak menyimpan login Meegle.
  Hanya jalan kalau pengguna mengaktifkannya (web → Pengaturan → Integrasi Meegle / Mac → Pengaturan → Umum, pref `meegle`).
  Link di tabel `external_links` (bukan kolom `todos`); judul (`[priority][state][node owner] nama`), tenggat & blok info di
  detail **di antara `----- sync from meegle -----` dan `----- end sync -----`** (tautan, priority, state, node owner; di atas &
  bawahnya catatan pengguna; garis rusak = blok baru ditambah di bawah, tidak pernah menghapus) milik Meegle dan disamakan tiap sinkron; sisa detail/kategori/prioritas milik pengguna,
  todo yang dihapus tidak diimpor ulang. Label "Meegle KEY" + "Buka di Meegle" (hanya https).
  **Format judul** (bagian & urutan, owner lengkap/depan, sembunyikan saya) = pref `meegleTitle`, diatur di web, Mac (Atur…) &
  Android (Pengaturan → Integrasi Meegle); judul disusun server dari `external_links.parts` — klien hanya pratinjau.
  Nama owner: lengkap / depan / belakang / inisial (`core.OwnerName`). **Isi blok info** (tautan, priority, state, owner, due,
  created, on going) = pref `meegleInfo` (`core.RenderInfo`), diatur di tiga klien yang sama; format berubah → `core.RerenderExternal`.
  ↻ tab Todo Android / "Sinkronkan sekarang" web = `POST /api/integrations/meegle/request-sync` (hanya meminta; Mac yang menjalankan).
  Tampil/tidaknya ↻ & "↻ sekalian sinkron Meegle" = pengaturan lokal per perangkat (Mac `LocalPrefs.showResyncButton` /
  `resyncMeegle`, Android `Prefs.showRefresh` / `refreshMeegle`), bawaan nyala.
- **Tidak ada fitur kirim teks antarperangkat** (Kiriman dihapus di 0.23.0 — itu fitur proyek lain, PasteLAN). Jangan
  ditambahkan lagi tanpa izin pemilik.
- **Tawaran aplikasi Android di web** (`components/AndroidAppCard.vue`, `src/androidApp.js`): spanduk di dashboard hanya
  untuk browser Android & bisa ditutup (diingat), kartu di Pengaturan & `/aplikasi`, ajakan di halaman masuk. Unduhan
  `/unduh/AITodo.apk` tetap wajib login.

## Aturan yang tidak boleh dilonggarkan

- **AI tidak pernah menulis database langsung.** Semua aksi lewat `internal/core` (validasi yang
  sama dengan form manual). Op baru di asisten = tambah ke whitelist `allowedOps`, validasi bentuk di
  `toOps`, eksekusi di `execute`, ringkasan di `preview`; aksi yang menghapus masuk `dangerousOps`.
- **Setiap query data pengguna memakai `user_id`.** Admin tidak mendapat endpoint untuk membaca
  todo/chat/ingatan pengguna lain.
- **API key AI hanya dari environment.** Jangan simpan di `settings`, jangan kirim ke klien, jangan
  log. Host provider baru → tambahkan ke `providerDefs` (allowlist) di `internal/ai/client.go`.
  Sama untuk `GITHUB_RELEASE_TOKEN` (`internal/release`): host tetap api.github.com, hanya file di
  `release.Assets` yang boleh diteruskan, dan endpoint `/api/app/mac/*` wajib login.
- **Ingatan** dipindai `core.ScanMemory` sebelum disimpan; jangan melemahkan pola rahasia/injeksi.
- **MCP** (`internal/httpapi/mcp.go`, `oauth.go`): `/mcp` hanya Bearer sesi jenis `mcp` (tanpa cookie), token MCP
  ditolak di `/api/`. Tool lewat `internal/core`, scope `read` hanya tool baca, **tidak ada tool hapus**, tanpa akses
  chat / Ingatan / pengaturan. OAuth: PKCE S256 wajib, persetujuan hanya dari sesi browser, `redirect_uri` harus
  terdaftar. Jangan longgarkan tanpa izin pemilik.
- **WhatsApp** (`internal/whatsapp`, WAHA): `WAHA_BASE_URL` / `WAHA_API_KEY` hanya dari environment (sama seperti API
  key AI). AI Todo memakai WAHA milik katilidev di VM yang sama (`docker-compose.waha.yml`) — **versi 2026.9.1, engine GOWS, tier
  CORE**: sejak WAHA 2026.6.1 fitur Plus (termasuk banyak session) gratis, jadi AI Todo boleh punya session / nomor pengirim
  sendiri dari admin (tetap satu nomor pengirim aktif untuk semua pengguna — keputusan pemilik); blok `waha` di
  `docker-compose.yml` sengaja dikomentari — jangan dinyalakan di VPS itu. Pesan dikirim penjadwal (`scheduler/whatsapp.go`)
  lewat antrean `Client.Queue`, hanya ke nomor milik pengguna itu (maks. 5) **atau grup pilihannya** (maks. 3, `waGroups`):
  pengguna menempel **tautan undangan grup** (`POST /api/whatsapp/groups`, `whatsapp.InviteCode` + `Client.JoinGroup`) → nomor
  pengirim bergabung ke grup itu; ID grup tidak bisa diketik langsung (`PUT /me/prefs` hanya boleh menghapus). Selalu ada panduan
  "Cara menambah grup" di web, Android & Mac (`WhatsAppGroupGuide`). Admin bisa mematikan grup (admin → WhatsApp → Akses pengguna,
  setting `wa_groups_off`). Isi todo di grup **bawaannya disembunyikan** (hanya jumlah + tautan; pengguna bisa menyalakan
  `waGroupContent`) karena terbaca semua anggota grup — keputusan pemilik, jangan dilonggarkan tanpa izin. Siapa yang boleh = admin → WhatsApp → **Akses
  pengguna** — setting `wa_access` `all`/`list` + `wa_users`, berlaku tanpa restart — atau `WAHA_USERS` selama admin belum mengaturnya),
  menghormati "sembunyikan isi". Isi pesan memang lewat WhatsApp — beda dengan FCM. Diatur di web, Android (Pengaturan →
  WhatsApp) & Mac (Pengaturan → tab WhatsApp, `WhatsAppPage`), semuanya lewat `PUT /api/me/prefs` (`waNumbers`, `waMorningTime`,
  `waEveningTime`, `waReminders`, `waGroups`, `waGroupContent`) + `POST /api/whatsapp/test`; bagian itu hanya muncul kalau
  `/api/me` → `whatsapp.enabled` (boleh menambah grup = `whatsapp.groups`).
  **Admin → WhatsApp** (`/admin/whatsapp`, `httpapi/admin_whatsapp.go`, pola WahaSettings + Simulator katilidev): status
  koneksi, session pengirim pilihan admin (setting `wa_session`, menimpa `WAHA_SESSION`; alamat & key tetap env), buat
  session + scan QR, akses pengguna (`PUT /api/admin/whatsapp/access`), saklar grup (`PUT /api/admin/whatsapp/groups`), kirim tes,
  dan log pesan `wa_messages` — **tanpa isi pesan, nomor / ID grup disamarkan** (`whatsapp.Mask`),
  karena isinya todo pengguna. Session yang **bukan** buatan AI Todo (`wa_owned_sessions`, mis. milik katilidev) hanya
  boleh dilihat & dipilih: stop / restart / logout / hapus ditolak 403 — jangan dilonggarkan tanpa izin pemilik.
- **Notifikasi**: semua lewat `push.Service.Notify` (kotak masuk + Web Push + FCM); WhatsApp tambahan dari penjadwal. Pesan FCM hanya berisi nomor
  notifikasi — isi tidak boleh dikirim lewat Google. `FCM_CREDENTIALS` hanya dari environment (sama seperti API key AI).
- Semua `/api/` wajib header `X-AITodo: 1`; cookie `HttpOnly + Secure + SameSite=Strict`; CSP
  tanpa `unsafe-*` (jangan pakai `v-html`, script/style inline, atau CDN).
- Jadwal pengingat dihitung server (`internal/schedule`), bukan AI. Waktu di database = RFC3339 UTC;
  tampilan memakai zona pengguna (`web/src/dates.js`).
- Jangan menyalin password contoh dari `.env.example`; server menolak berjalan dengannya.
- Pembaruan PWA diatur `web/src/update.js` (service worker mode `prompt`, registrasi lewat
  `virtual:pwa-register`; muat ulang otomatis dibatasi `AUTO_GUARD_MS` supaya tidak loop — jangan dihapus). Jangan kembali ke `injectRegister: 'script'` / `autoUpdate`; `sw.js` & `index.html`
  harus tetap `Cache-Control: no-cache` (`internal/webui`).

## Versi

`VERSION` (format `a.b.c`): fitur baru → naik `b`, perbaikan/gaya minor → naik `c`, breaking →
naik `a`. PR yang hanya mengubah dokumentasi/CI tidak menaikkan versi. Satu versi untuk semuanya:
samakan `web/package.json` dan `Resources/Info.plist` (`CFBundleShortVersionString` = VERSION,
`CFBundleVersion` +1). CI menolak kalau Info.plist ≠ VERSION. Merge ke `main` dengan versi yang belum
punya tag → rilis `v<versi>` berisi `AITodo.zip`.
