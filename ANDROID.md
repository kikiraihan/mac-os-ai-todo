# Aplikasi Android

Kode: [`android/`](android/) — Kotlin + Jetpack Compose (Material 3, aksen teal yang sama dengan web & Mac),
minSdk 26 (Android 8), satu APK untuk server mana pun.

## Fitur

- Tab **Asisten | Todo | Pengingat | Catatan** di atas, berupa segmented control seperti popover Mac
  (bawaan: Todo, tab terakhir diingat). Gestur geser
  seperti PWA di HP: kanan = aksi utama (selesai / tunda / sematkan / salin), kiri = hapus (dikonfirmasi);
  setiap aksi juga ada lewat ketuk (lembar ubah) atau tekan lama (menu). Aksi geser baru jalan kalau baris digeser
  lewat 55% lebarnya lalu dilepas; geser sedikit / kibas cepat = kembali. Getaran membantu merasakan posisinya: tik saat
  mulai digeser, getar saat batas 55% tercapai, tik saat batal (digeser balik), getar konfirmasi saat aksi jalan.
- **Geser kiri/kanan di badan halaman = pindah tab** (pager): halaman ikut bergerak mengikuti jari dan tab sebelah tampil
  di sampingnya; jari ke kiri = tab berikutnya (Asisten → Todo → Pengingat → Catatan), jari ke kanan = sebelumnya, tidak
  memutar di ujung. Lepas setelah ≥25% lebar layar atau dikibas cepat = menempel ke tab itu (tik getar). Bisa dimatikan
  dan jaraknya diatur (Pendek 15% / Sedang 25% / Jauh 40%) di Pengaturan → Tampilan → "Geser untuk pindah tab". Geseran di baris yang bisa digeser, carousel chip & kolom teks tetap milik elemen itu — geser di
  latar kosong, judul kelompok, filter, atau area chat untuk pindah tab.
- **Geser baris untuk aksi** (kanan = selesai / tunda / sematkan, kiri = hapus) bisa dimatikan per tab — Todo, Pengingat,
  Catatan — di Pengaturan → Tampilan → "Geser baris untuk aksi" (bawaan nyala). Mati = aksi lewat ketuk (pratinjau) atau
  tekan lama saja, dan geser di baris itu ikut memindah tab.
- Gaya mengikuti aplikasi Muse: latar abu muda, daftar & pengaturan di kartu putih membulat berkelompok, tombol bulat,
  kolom cari & kotak pesan berbentuk pil.
- Menu bawaan **hamburger** seperti aplikasi Claude: ≡ di kiri bar atas membuka laci samping berisi
  tab Asisten / Todo / Pengingat / Catatan + profil & ⚙ di bawah. Bisa diganti di Pengaturan → Tampilan → Menu:
  **Atas** (ikon tab di atas, ⚙ di samping), **Datar** (seperti bar tab web di HP: ikon + nama
  tab di atas, Pengaturan item terakhir), **Penuh** (bawaan ikon saja, bar selebar layar
  tanpa margin & sudut membulat; tab terpilih tetap kotak putih membulat) atau **Bawah** (tab di bawah layar).
  Tidak ada judul halaman: konten langsung mulai di bawah menu (Datar & Penuh: ↻ di samping filter Todo, hapus
  riwayat chat di samping kotak pesan).
  Datar & Penuh: switch **Nama tab di menu** = ikon + nama atau ikon saja (diingat per gaya).
- Chat: pesan yang dikirim langsung tampil, tiga titik "mengetik" hanya sampai teks pertama datang, lalu jawaban
  **mengalir kata per kata** dengan kursor berkedip (jawaban asisten = teks langsung tanpa gelembung). **Cari** di Todo, Pengingat, dan Catatan (semua kata,
  huruf besar/kecil & aksen diabaikan — sama dengan Mac).
- Pengaturan → **Tampilan**: kelompokkan Todo / Pengingat / Catatan menurut Hari atau Kategori (bawaan: tanpa kelompok).
  Pengingat: hari = bunyi berikutnya, kategori = kategori todo terkait. Catatan: hari = terakhir diubah.
  Switch **Kelompok bisa dilipat** (bawaan mati): ketuk judul kelompok untuk buka/tutup (panah ⌄ / ›); yang dilipat diingat.
  Saat mencari, semua kelompok terbuka supaya hasilnya langsung terlihat.
- Pengaturan → **WhatsApp** (muncul kalau server memasang WAHA untuk akun ini): nomor tujuan (maks. 5), jam pesan pagi
  & malam (Matikan = mati), pengingat ikut dikirim, **Kirim tes** — sama dengan web & Mac.
- Asisten: hapus riwayat chat (ikon 🗑 di header, dikonfirmasi). Pengaturan → **Asisten**: pilih model AI bawaan
  (tersimpan di server, sama dengan Mac & web).
- **Notifikasi dari server** dengan tombol langsung, tanpa membuka aplikasi:
  - Todo / tenggat → **Selesai** & **Salin** ("Judul" + baris kosong + detail; Android 13+ menampilkan konfirmasi sistem)
  - Pengingat → **Tunda 10 mnt**
- **Bagikan → AI Todo** dari aplikasi lain: jadi todo hari ini atau catatan.
- **Unduh dari web**: halaman masuk (browser Android) menawarkan aplikasi; setelah login, spanduk "Pasang aplikasi
  Android" di dashboard (hanya browser Android, bisa ditutup & diingat), bagian **Aplikasi Android** di Pengaturan,
  dan halaman `/aplikasi`. Tautan `/unduh/AITodo.apk` wajib login (belum login → halaman masuk → kembali ke `/aplikasi`).
- Pembaruan lewat server (Pengaturan → Periksa pembaruan): `AITodo.apk` diunduh lewat `/api/app/android/*`
  (wajib login; repo GitHub boleh private). Android sendiri memastikan tanda tangan APK sama.

## 1. Jalur notifikasi

Server menyimpan setiap notifikasi di **kotak masuk** (`GET /api/notifications?after=<id>`). Aplikasi membacanya lewat:

| Mode | Kapan | Catatan |
|---|---|---|
| **FCM** (disarankan) | server mengisi `FCM_*` di `.env` dan HP punya Google Play | hemat baterai, tetap sampai saat HP tidur. Pesan FCM **hanya berisi nomor notifikasi** — judul, isi, dan teks Salin diambil langsung dari server AI Todo, jadi tidak lewat Google |
| **Koneksi langsung** | tanpa FCM | layanan latar depan long-poll `/api/changes` + notifikasi tetap "Terhubung ke server". Izinkan "berjalan tanpa pembatasan baterai" (tombol di Pengaturan aplikasi) |

Pengenal Firebase (bukan rahasia) dikirim server ke aplikasi yang sudah login (`GET /api/app/android/config`), jadi
tidak ada `google-services.json` di repo.

## 2. Menyalakan FCM (pemilik)

1. [console.firebase.google.com](https://console.firebase.google.com) → buat proyek (Analytics tidak perlu).
2. **Add app → Android**, package `com.kikiraihan.aitodo`. Catat dari *Project settings → General → Your apps*:
   **App ID** (`1:…:android:…`), **Web API key** (`AIza…`), dan **Project number** (= sender ID).
3. *Project settings → Service accounts → Generate new private key* → berkas JSON (**rahasia**).
4. Di `.env` VPS (tempel sendiri, jangan lewat chat):
   ```
   FCM_CREDENTIALS={"type":"service_account",...}   # satu baris; atau base64 JSON-nya
   FCM_ANDROID_APP_ID=1:1234567890:android:abc123
   FCM_API_KEY=AIza...
   FCM_SENDER_ID=1234567890
   ```
5. `make up`. Log server saat start: `FCM proyek <id>: aktif`. Buka aplikasi Android → Pengaturan → Notifikasi
   harus menulis "Lewat Firebase Cloud Messaging".

## 3. Kunci tanda tangan rilis (pemilik, sekali)

APK rilis harus selalu ditandatangani kunci yang sama, kalau tidak Android menolak pembaruan.

```bash
keytool -genkeypair -v -keystore aitodo.jks -alias aitodo -keyalg RSA -keysize 4096 -validity 10000
base64 -w0 aitodo.jks > aitodo.jks.b64
```

GitHub → repo → Settings → Secrets and variables → Actions:
`ANDROID_KEYSTORE_B64` (isi `aitodo.jks.b64`), `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS` (`aitodo`),
`ANDROID_KEY_PASSWORD`. Simpan `aitodo.jks` + password di tempat aman (hilang = pengguna harus pasang ulang).

Tanpa secret ini workflow tetap membangun & menguji, tapi rilis tidak berisi `AITodo.apk` (hanya artefak
`AITodo-debug.apk` di halaman run Actions).

## 4. Build & tes lokal

```bash
cd android
echo "sdk.dir=$ANDROID_HOME" > local.properties   # sekali
./gradlew testDebugUnitTest assembleDebug          # APK: app/build/outputs/apk/debug/app-debug.apk
```

Build debug memakai package `com.kikiraihan.aitodo.debug` (bisa terpasang berdampingan dengan versi rilis;
FCM hanya untuk package rilis). Versi = `VERSION` di akar repo; `versionCode` = a·10000 + b·100 + c otomatis.
Server lokal: alamat `http://10.0.2.2:8080` (emulator) diizinkan tanpa HTTPS; selain itu wajib HTTPS.
