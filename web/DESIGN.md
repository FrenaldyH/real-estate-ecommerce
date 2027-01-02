---
version: alpha
name: RumahKu
description: Situs pencarian properti. Padat untuk membandingkan, tenang untuk memutuskan.
colors:
  primary: "#0C64C2"
  accent: "#FEC410"
  light:
    page: "#F5FAFD"
    surface: "#FFFFFF"
    raised: "#FFFFFF"
    soft: "#E8F2FB"
    ink: "#132757"
    muted: "#5B6576"
    line: "#D3DFEB"
    card-line: "#D3DFEB"
    field: "#7D8B9F"
    primary: "#0C64C2"
    primary-hover: "#094C94"
    on-primary: "#FFFFFF"
    link: "#0C64C2"
    link-hover: "#094C94"
    kind: "#0C64C2"
    badge: "#FEC410"
    on-badge: "#132757"
    search: "#FEC410"
    search-hover: "#FFD451"
    on-search: "#132757"
    hero-start: "#132757"
    hero-middle: "#0C4A94"
    hero-end: "#0C64C2"
    on-hero: "#FFFFFF"
    hero-focus: "#FEC410"
    photo-overlay: "#132757"
    on-photo-overlay: "#FFFFFF"
    success: "#1B6E3C"
    warning: "#8A5A00"
    error: "#A8281E"
    star: "#B97F00"
  dark:
    page: "#0F1114"
    surface: "#181B20"
    raised: "#20242A"
    soft: "#272C33"
    ink: "#ECEEF1"
    muted: "#A0A7B1"
    line: "#2C3138"
    card-line: "#181B20"
    field: "#747D8A"
    primary: "#1F6AD3"
    primary-hover: "#2470DC"
    on-primary: "#FFFFFF"
    link: "#7FB0F0"
    link-hover: "#A9CBF6"
    kind: "#A0A7B1"
    badge: "#3A3012"
    on-badge: "#F2CC60"
    search: "#1F6AD3"
    search-hover: "#2470DC"
    on-search: "#FFFFFF"
    hero-start: "#181B20"
    hero-middle: "#181B20"
    hero-end: "#181B20"
    on-hero: "#ECEEF1"
    hero-focus: "#7FB0F0"
    photo-overlay: "#0F1114"
    on-photo-overlay: "#FFFFFF"
    success: "#7CC79A"
    warning: "#E0B65C"
    error: "#F0938A"
    star: "#E6B422"
typography:
  headline-lg:
    fontFamily: Work Sans
    fontSize: 28px
    fontWeight: 700
    lineHeight: 1.2
    letterSpacing: -0.01em
  headline-hero:
    fontFamily: Work Sans
    fontSize: 24px
    fontWeight: 700
    lineHeight: 1.2
  headline-md:
    fontFamily: Work Sans
    fontSize: 20px
    fontWeight: 700
    lineHeight: 1.3
  price-lg:
    fontFamily: Work Sans
    fontSize: 26px
    fontWeight: 700
    lineHeight: 1.2
  price-md:
    fontFamily: Work Sans
    fontSize: 21px
    fontWeight: 700
    lineHeight: 1.2
  price-sm:
    fontFamily: Work Sans
    fontSize: 18px
    fontWeight: 700
    lineHeight: 1.2
  title-md:
    fontFamily: Work Sans
    fontSize: 16px
    fontWeight: 600
    lineHeight: 1.3
  body-md:
    fontFamily: Work Sans
    fontSize: 16px
    fontWeight: 400
    lineHeight: 1.5
  body-sm:
    fontFamily: Work Sans
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.45
  label-md:
    fontFamily: Work Sans
    fontSize: 16px
    fontWeight: 600
    lineHeight: 1.25
  label-sm:
    fontFamily: Work Sans
    fontSize: 14px
    fontWeight: 600
    lineHeight: 1.3
  caption:
    fontFamily: Work Sans
    fontSize: 13px
    fontWeight: 600
    lineHeight: 1.3
spacing:
  xs: 4px
  sm: 8px
  md: 12px
  lg: 16px
  xl: 24px
  2xl: 32px
  3xl: 48px
  touch-min: 44px
  content-max: 1180px
  form-max: 768px
  narrow-max: 448px
  prose-max: 65ch
rounded:
  sm: 4px
  md: 8px
  full: 9999px
motion:
  icon-move:
    duration: 180ms
    delay: 0ms
    timingFunction: cubic-bezier(0.2, 0, 0, 1)
  pop:
    duration: 240ms
    delay: 0ms
    timingFunction: cubic-bezier(0.2, 0, 0, 1)
  state-change:
    duration: 120ms
    delay: 0ms
    timingFunction: ease-out
  surface-enter:
    duration: 160ms
    delay: 0ms
    timingFunction: cubic-bezier(0.2, 0, 0, 1)
  surface-exit:
    duration: 100ms
    delay: 0ms
    timingFunction: cubic-bezier(0.3, 0, 1, 1)
components:
  button-primary:
    backgroundColor: "{colors.light.primary}"
    textColor: "{colors.light.on-primary}"
    typography: "{typography.label-md}"
    rounded: "{rounded.md}"
    height: 44px
    padding: 0 20px
  button-primary-hover:
    backgroundColor: "{colors.light.primary-hover}"
    textColor: "{colors.light.on-primary}"
  button-quiet:
    backgroundColor: "{colors.light.surface}"
    textColor: "{colors.light.ink}"
    typography: "{typography.label-md}"
    rounded: "{rounded.md}"
    height: 44px
    padding: 0 20px
  button-quiet-hover:
    backgroundColor: "{colors.light.soft}"
    textColor: "{colors.light.ink}"
  button-danger:
    backgroundColor: "{colors.light.surface}"
    textColor: "{colors.light.error}"
    typography: "{typography.label-md}"
    rounded: "{rounded.md}"
    height: 44px
    padding: 0 20px
  button-search:
    backgroundColor: "{colors.light.search}"
    textColor: "{colors.light.on-search}"
    typography: "{typography.label-md}"
    rounded: "{rounded.md}"
    height: 48px
    padding: 0 20px
  input:
    backgroundColor: "{colors.light.surface}"
    textColor: "{colors.light.ink}"
    typography: "{typography.body-md}"
    rounded: "{rounded.md}"
    height: 44px
    padding: 8px 12px
  suggestion-active:
    backgroundColor: "{colors.light.soft}"
    textColor: "{colors.light.ink}"
    rounded: "{rounded.sm}"
    height: 44px
  filter-choice:
    backgroundColor: "{colors.light.surface}"
    textColor: "{colors.light.ink}"
    rounded: "{rounded.full}"
    height: 44px
    padding: 0 14px
  filter-choice-selected:
    backgroundColor: "{colors.light.primary}"
    textColor: "{colors.light.on-primary}"
    rounded: "{rounded.full}"
  filter-tag:
    backgroundColor: "{colors.light.soft}"
    textColor: "{colors.light.link-hover}"
    typography: "{typography.label-sm}"
    rounded: "{rounded.full}"
    height: 44px
    padding: 0 12px
  property-card:
    backgroundColor: "{colors.light.surface}"
    textColor: "{colors.light.ink}"
    rounded: "{rounded.md}"
  property-card-price:
    backgroundColor: "{colors.light.surface}"
    textColor: "{colors.light.ink}"
    typography: "{typography.price-md}"
  property-card-place:
    backgroundColor: "{colors.light.surface}"
    textColor: "{colors.light.muted}"
    typography: "{typography.body-sm}"
  featured-badge:
    backgroundColor: "{colors.light.badge}"
    textColor: "{colors.light.on-badge}"
    typography: "{typography.caption}"
    rounded: "{rounded.sm}"
    padding: 1px 6px
  photo-status:
    backgroundColor: "{colors.light.photo-overlay}"
    textColor: "{colors.light.on-photo-overlay}"
    typography: "{typography.label-sm}"
  panel:
    backgroundColor: "{colors.light.surface}"
    textColor: "{colors.light.ink}"
    rounded: "{rounded.md}"
    padding: 24px
  toast:
    backgroundColor: "{colors.light.ink}"
    textColor: "{colors.light.surface}"
    typography: "{typography.label-sm}"
    rounded: "{rounded.md}"
    padding: 12px 16px
  chat-button:
    backgroundColor: "{colors.light.primary}"
    textColor: "{colors.light.on-primary}"
    rounded: "{rounded.full}"
    size: 56px
  button-primary-dark:
    backgroundColor: "{colors.dark.primary}"
    textColor: "{colors.dark.on-primary}"
  button-search-dark:
    backgroundColor: "{colors.dark.search}"
    textColor: "{colors.dark.on-search}"
  featured-badge-dark:
    backgroundColor: "{colors.dark.badge}"
    textColor: "{colors.dark.on-badge}"
  filter-tag-dark:
    backgroundColor: "{colors.dark.soft}"
    textColor: "{colors.dark.link-hover}"
  property-card-dark:
    backgroundColor: "{colors.dark.surface}"
    textColor: "{colors.dark.ink}"
---

# Desain RumahKu

Nilai di blok YAML adalah acuan. Warnanya disalin ke `@src/index.css`, dan `npm test` gagal kalau keduanya berbeda. Kalau penjelasan di bawah berbeda dengan blok itu, blok YAML yang benar.

## Overview

RumahKu membantu orang mencari properti yang dijual atau disewa di Indonesia. Ini proyek portofolio dengan data contoh.

**Siapa yang memakainya**

| Peran | Yang ingin diselesaikan |
|---|---|
| Pengunjung | Membandingkan banyak properti dengan cepat, lalu menghubungi agen |
| Pengguna | Menyimpan properti dan menulis ulasan |
| Agen | Memasang dan memperbarui properti tanpa bingung |
| Pemilik situs | Memutuskan pengajuan agen |

**Prinsip utama: padat untuk membandingkan, tenang untuk memutuskan.**

- *Padat* berarti harga, luas, lokasi, dan kamar terlihat tanpa membuka properti. Ini diambil dari aplikasi travel.
- *Tenang* berarti tidak ada yang mendesak pengunjung. Membeli rumah adalah keputusan besar, bukan belanja kilat.

Kalau dua prinsip ini berbenturan, halaman hasil pencarian memilih padat, dan halaman lain memilih tenang.

**Kesan yang dituju:** tepercaya, jelas, dan rapi. Birunya terinspirasi dari situs Institut Teknologi Sepuluh Nopember (ITS). RumahKu **bukan** situs resmi ITS, jadi logo, nama, dan fotonya tidak boleh dipakai.

## Colors

Satu biru untuk semua yang bisa ditekan, navy untuk teks, dan kuning hanya untuk menandai. Warna lain hanya dipakai untuk memberi tahu status. Di mode gelap, latarnya abu arang dan warna dipakai lebih hemat lagi.

| Token | Terang | Gelap | Dipakai untuk |
|---|---|---|---|
| `page` | `#F5FAFD` | `#0F1114` | Latar halaman, dan latar kolom pencarian di beranda |
| `surface` | `#FFFFFF` | `#181B20` | Kartu, panel, header, input |
| `raised` | `#FFFFFF` | `#20242A` | Yang melayang: dropdown filter, rekomendasi, dialog, chatbot |
| `soft` | `#E8F2FB` | `#272C33` | Label filter, baris atau tombol yang disorot, tempat foto kosong, footer |
| `ink` | `#132757` | `#ECEEF1` | Judul, isi, harga |
| `muted` | `#5B6576` | `#A0A7B1` | Lokasi, keterangan, petunjuk |
| `line` | `#D3DFEB` | `#2C3138` | Garis pemisah dan garis yang melayang; hanya hiasan |
| `card-line` | `#D3DFEB` | `#181B20` | Garis kartu, panel, dan header. Di mode gelap sama dengan `surface`, jadi tidak terlihat |
| `field` | `#7D8B9F` | `#747D8A` | Garis input dan tombol; harus terlihat jelas |
| `primary` | `#0C64C2` | `#1F6AD3` | **Isi** tombol utama dan pilihan aktif. Bukan untuk teks |
| `primary-hover` | `#094C94` | `#2470DC` | Isi tombol utama yang disorot |
| `on-primary` | `#FFFFFF` | `#FFFFFF` | Teks di atas `primary` |
| `link` | `#0C64C2` | `#7FB0F0` | **Teks** tautan, garis pilihan aktif, garis fokus |
| `link-hover` | `#094C94` | `#A9CBF6` | Tautan yang disorot, teks di label filter dan susunan aktif |
| `kind` | `#0C64C2` | `#A0A7B1` | Tipe properti di kartu |
| `badge` | `#FEC410` | `#3A3012` | Label "Pilihan" dan nilai bintang yang dipilih |
| `on-badge` | `#132757` | `#F2CC60` | Teks di atas `badge` |
| `search` | `#FEC410` | `#1F6AD3` | Tombol Cari di beranda |
| `search-hover` | `#FFD451` | `#2470DC` | Tombol Cari yang disorot |
| `on-search` | `#132757` | `#FFFFFF` | Teks di atas `search` |
| `hero-start` | `#132757` | `#181B20` | Bagian atas beranda, kiri |
| `hero-middle` | `#0C4A94` | `#181B20` | Bagian atas beranda, tengah |
| `hero-end` | `#0C64C2` | `#181B20` | Bagian atas beranda, kanan |
| `on-hero` | `#FFFFFF` | `#ECEEF1` | Teks di bagian atas beranda |
| `hero-focus` | `#FEC410` | `#7FB0F0` | Garis fokus di bagian atas beranda |
| `photo-overlay` | `#132757` | `#0F1114` | Pita status di atas foto, kepekatan 90% |
| `on-photo-overlay` | `#FFFFFF` | `#FFFFFF` | Teks di atas pita status |
| `success` | `#1B6E3C` | `#7CC79A` | Disetujui, tersedia |
| `warning` | `#8A5A00` | `#E0B65C` | Menunggu |
| `error` | `#A8281E` | `#F0938A` | Pesan error, tombol berbahaya, hati yang aktif, ditolak |
| `star` | `#B97F00` | `#E6B422` | Bintang ulasan |

- **`primary` dan `link` dipisah** karena tugasnya berbeda. Biru yang cukup gelap untuk teks putih di atasnya terlalu redup untuk dijadikan teks di latar gelap.
- `accent` `#FEC410` hanya untuk atap logo dan sama di kedua mode. Kuning tidak pernah menjadi warna teks di latar terang, karena kontrasnya hanya 1,60.
- Bagian atas beranda selalu ditulis `linear-gradient(100deg, hero-start, hero-middle 60%, hero-end)`. Di mode gelap ketiga warnanya sama, jadi hasilnya datar tanpa aturan tambahan.

### Status

Status selalu ditulis dengan kata. Warna hanya membantu, karena tidak semua orang bisa membedakan warna.

| Status | Teks | Warna | Tempat |
|---|---|---|---|
| `available` | Tersedia | `success` | Hanya di daftar milik agen; pengunjung tidak perlu melihatnya |
| `sold` | Terjual | `photo-overlay` | Pita di bawah foto |
| `rented` | Tersewa | `photo-overlay` | Pita di bawah foto |
| `inactive` | Tidak aktif | `muted` | Hanya di daftar milik agen |
| `pending` | Menunggu | `warning` | Pengajuan agen |
| `approved` | Disetujui | `success` | Pengajuan agen |
| `rejected` | Ditolak | `error` | Pengajuan agen |

### Kontras

Batas minimal: teks 4,5 dan garis atau ikon yang bermakna 3 (WCAG 2.2 AA).

| Pasangan | Terang | Gelap |
|---|---|---|
| `ink` di `surface` | 14,43 | 14,85 |
| `ink` di `page` | 13,72 | 16,27 |
| `ink` di `raised` | 14,43 | 13,41 |
| `ink` di `soft` | 12,73 | 12,09 |
| `muted` di `surface` | 5,89 | 7,12 |
| `muted` di `page` | 5,60 | 7,79 |
| `muted` di `raised` | 5,89 | 6,43 |
| `muted` di `soft` | 5,19 | 5,79 |
| `link` di `surface` | 5,81 | 7,70 |
| `link` di `page` | 5,52 | 8,44 |
| `link` di `raised` | 5,81 | 6,96 |
| `link` di `soft` | 5,12 | 6,27 |
| `link-hover` di `soft` | 7,49 | 8,41 |
| `kind` di `surface` | 5,81 | 7,12 |
| `on-primary` di `primary` | 5,81 | 5,17 |
| `on-primary` di `primary-hover` | 8,49 | 4,74 |
| `on-search` di `search` | 9,01 | 5,17 |
| `on-search` di `search-hover` | 10,16 | 4,74 |
| `on-badge` di `badge` | 9,01 | 8,43 |
| `on-hero` di `hero-end` | 5,81 | 14,85 |
| `on-photo-overlay` di `photo-overlay` | 14,43 | 18,91 |
| `success` di `surface` | 6,28 | 8,63 |
| `warning` di `surface` | 5,93 | 9,06 |
| `error` di `surface` | 7,03 | 7,60 |
| `error` di `raised` | 7,03 | 6,86 |
| `primary` di `surface` | 5,81 | 3,34 |
| `primary` di `raised` | 5,81 | 3,01 |
| `field` di `surface` | 3,46 | 4,15 |
| `field` di `page` | 3,29 | 4,54 |
| `field` di `raised` | 3,46 | 3,74 |
| `star` di `surface` | 3,44 | 8,97 |

`primary`, `field`, dan `star` memakai batas 3, karena bukan teks. `on-hero` diukur di ujung kanan gradasi, yaitu tempat kontrasnya paling rendah.

### Mode terang dan gelap

- Awalnya mengikuti pengaturan perangkat (`prefers-color-scheme`).
- Tombol di header menggantinya. Pilihan disimpan di `localStorage` dengan kunci `rumahku-tema`, isinya `terang` atau `gelap`.
- Mode dipasang sebagai `data-theme` di elemen `<html>`, dan `color-scheme` ikut diganti supaya input dan scrollbar bawaan browser juga berubah.
- Mode harus terpasang **sebelum** halaman digambar, supaya layar tidak berkedip putih. CSP situs melarang skrip di dalam HTML, jadi pakai file kecil tersendiri di `web/public`, dimuat di `<head>`.
- Komponen memakai nama token, bukan kode warna. Dengan begitu, tidak ada komponen yang perlu aturan khusus untuk mode gelap.

**Aturan mode gelap**

- Latarnya abu arang, bukan biru tua dan bukan hitam pekat. Kalau latar, kartu, dan tombol sama-sama biru, tidak ada yang menonjol dan fotonya kalah.
- Biru hanya untuk tombol utama, pilihan aktif, tautan, dan fokus. Kuning hanya untuk atap logo, label "Pilihan", dan bintang.
- Tidak ada gradasi, cahaya di sekitar elemen, atau bidang berwarna yang luas.
- Semakin tinggi letaknya, semakin terang: `page`, `surface`, `raised`, lalu `soft` untuk yang disorot. Kartu dibedakan dari latar lewat terangnya, bukan garis.
- Teksnya putih lembut (`ink`), bukan `#FFFFFF`, supaya tidak menyilaukan. Putih penuh hanya di atas `primary`, `search`, dan foto.
- Foto tidak digelapkan. Pengunjung perlu melihat warna aslinya.

## Typography

Satu keluarga huruf: **Work Sans**. Gratis (lisensi OFL) dan angkanya mudah dibaca. Pasang lewat paket `@fontsource-variable/work-sans`, bukan Google Fonts, karena CSP situs memblokir font dari alamat lain. Cadangannya `system-ui, sans-serif`.

| Tingkat | Ukuran | Tebal | Dipakai untuk |
|---|---|---|---|
| `headline-lg` | 28 px | 700 | Judul halaman (`h1`), satu per halaman |
| `headline-hero` | 24 px | 700 | `h1` di bagian atas beranda; sengaja kecil supaya properti cepat terlihat |
| `headline-md` | 20 px | 700 | Judul bagian (`h2`) dan judul panel |
| `price-lg` | 26 px | 700 | Harga di halaman detail |
| `price-md` | 21 px | 700 | Harga di kartu, laptop |
| `price-sm` | 18 px | 700 | Harga di kartu, HP |
| `title-md` | 16 px | 600 | Judul kartu (`h3`) |
| `body-md` | 16 px | 400 | Isi, deskripsi, input |
| `body-sm` | 14 px | 400 | Lokasi, rincian kartu, petunjuk |
| `label-md` | 16 px | 600 | Tombol, menu |
| `label-sm` | 14 px | 600 | Label input, label filter, pita status |
| `caption` | 13 px | 600 | Tipe properti, label "Pilihan", harga per m² |

- Ukuran terkecil 13 px. Input minimal 16 px, karena iPhone memperbesar halaman kalau hurufnya lebih kecil.
- Hanya tiga ketebalan: 400, 600, dan 700.
- Angka di susunan Daftar memakai `font-variant-numeric: tabular-nums`, supaya harga sejajar dari atas ke bawah.
- Judul kartu paling banyak dua baris, lalu dipotong dengan "…". Judul lengkapnya ada di halaman detail.
- Deskripsi panjang paling lebar 65 karakter per baris.
- Rata kiri. Hanya harga di susunan Daftar laptop yang rata kanan.

## Layout

**Jarak** memakai skala 4, 8, 12, 16, 24, 32, dan 48 px. Jangan memakai angka di luar skala ini.

| Tempat | Jarak |
|---|---|
| Ikon ke teks | 8 px |
| Antar kartu | 12 px |
| Isi kartu | 12 px atas dan bawah, 16 px kiri dan kanan |
| Isi panel | 24 px; 16 px di HP |
| Antar bagian halaman | 32 px |
| Judul halaman ke isi | 24 px |
| Tepi layar | 24 px; 16 px di HP |

**Lebar isi:** halaman biasa 1180 px, formulir properti 768 px, serta masuk dan daftar 448 px. Semuanya di tengah.

**Ukuran layar** memakai bawaan Tailwind. Tulis gaya HP dulu, lalu tambahkan untuk layar yang lebih lebar.

| Layar | Grid properti | Daftar properti | Detail properti |
|---|---|---|---|
| di bawah 340 px | 1 kolom | Foto 96 px di kiri | 1 kolom |
| 340–767 px | 2 kolom | Foto 116 px di kiri, harga di bawah isi | 1 kolom, harga dan kontak di atas deskripsi |
| 768–1023 px | 3 kolom | Foto 210 px, harga di kolom kanan | 1 kolom |
| mulai 1024 px | 4 kolom | Foto 210 px, harga di kolom kanan 200 px | 2 kolom: isi dan kolom kanan 352 px |

Di layar 1366 × 850, minimal 4 kartu utuh harus terlihat tanpa menggulir.

Halaman tidak boleh melebar ke samping di lebar 320 px ke atas.

### Panduan per halaman

| Halaman | Alamat | Susunan dan aturan |
|---|---|---|
| Cari properti | `/` | Bagian atas bergradasi, bilah alat, label filter, hasil, pembagi halaman. Semua filter tersimpan di alamat, supaya hasil bisa dibagikan dan tombol kembali berfungsi |
| Detail properti | `/properti/:id` | Galeri, lalu tipe, judul, alamat, deskripsi, ukuran, rincian, dan ulasan. Harga dan kontak agen di kolom kanan yang ikut bergulir |
| Daftar agen | `/agen` | Kartu panel 1, 2, atau 3 kolom: nama, kantor, deskripsi |
| Profil agen | `/agen/:username` | Nama, kantor, sejak kapan, deskripsi, tombol telepon, lalu properti miliknya dengan kartu yang sama |
| Masuk | `/masuk` | Kolom sempit. Setelah masuk, kembali ke halaman asal |
| Daftar | `/daftar` | Kolom sempit. Peringatan agar tidak memakai data asli selalu di atas formulir |
| Profil | `/profil` | Panel terpisah: data diri, ganti password, status agen, hapus akun. Hapus akun selalu paling bawah |
| Wishlist | `/wishlist` | Judul dan kartu properti, mengikuti pilihan Grid atau Daftar |
| Properti saya | `/properti-saya` | Baris dengan foto kecil, judul, harga, status, tombol Ubah dan Hapus. Tombol "Tambah properti" di kanan atas |
| Tambah properti | `/properti-saya/baru` | Satu panel formulir. Setelah disimpan, lanjut ke halaman ubah untuk menambah foto |
| Ubah properti | `/properti-saya/:id` | Panel foto, fasilitas, lalu data properti |
| Pengajuan agen | `/pengajuan-agen` | Yang menunggu tampil dulu. Tombol Tolak di kiri dan Setujui di kanan. Panel pengetahuan chatbot di bawah |
| Tidak ditemukan | alamat lain | Pesan kosong dengan tautan ke pencarian |
| Halaman error | saat halaman gagal | Sama seperti di atas, tanpa header, dan tanpa menampilkan pesan teknis |

Daftar alamat halaman ada di `@src/main.tsx`.

## Elevation & Depth

Garis dulu, bayangan belakangan. Bayangan hanya untuk yang melayang di atas halaman.

| Tingkat | Tampilan | Dipakai untuk |
|---|---|---|
| Datar | Latar `surface`, garis 1 px `card-line`, tanpa bayangan | Kartu, panel, header |
| Melayang | Latar `raised`, garis `line`, dan `0 12px 32px rgb(19 39 87 / 20%)` | Dropdown filter, rekomendasi, chatbot |
| Teratas | Latar `raised`, bayangan yang sama dan latar belakang hitam 50% | Dialog konfirmasi |

Urutan lapisan (`z-index`): tombol hati 10, dropdown dan rekomendasi 20, chatbot 30, pesan singkat 40. Dialog memakai elemen `<dialog>` bawaan, yang selalu paling atas.

Di mode gelap, bayangannya `0 12px 32px rgb(0 0 0 / 50%)`.

## Shapes

| Sudut | Dipakai untuk |
|---|---|
| 4 px (`sm`) | Label "Pilihan", label sertifikat, baris rekomendasi |
| 8 px (`md`) | Tombol, input, kartu, panel, dropdown, dialog, galeri |
| Bulat penuh (`full`) | Pilihan filter, label filter, tombol hati, tombol chatbot |

**Foto:** kartu grid 16:10, susunan Daftar setinggi kartunya, galeri 16:7 di laptop dan 4:3 di HP (paling tinggi 480 px), foto kecil galeri 3:2. Selalu `object-fit: cover`. Ukurannya dipesan sebelum foto termuat, supaya isi halaman tidak bergeser.

### Logo

Logo RumahKu adalah **tulisan**, dengan garis atap kuning di atas huruf K.

- Tulisan "RumahKu" dengan R dan K besar, Work Sans 700, 21 px di header, warna `ink`.
- Atapnya garis `accent` dengan ujung membulat, selebar 18 px, tepat di tengah atas huruf K.
- Ruang kosong di sekelilingnya minimal setinggi huruf K. Lebar terkecil 90 px.
- Di mode gelap, di atas navy, atau di atas foto, tulisannya putih dan atapnya tetap kuning.
- Atap hanya hiasan. Nama tetap terbaca tanpa atap, jadi kontras kuning di atas putih bukan masalah di sini.
- Di header, logo adalah tautan ke beranda dengan nama "RumahKu" untuk pembaca layar.

**Ikon** untuk tab browser memakai huruf K beratap di atas kotak navy, supaya terlihat di tab terang maupun gelap. Isi `icon.svg`:

```svg
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">
  <rect width="32" height="32" rx="6" fill="#132757"/>
  <path d="M7 12.5l9-6 9 6" fill="none" stroke="#FEC410" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>
  <path d="M11.5 14.5V26M21 14.5l-9 7M15 19.3L21.500 26" fill="none" stroke="#FFFFFF" stroke-width="3.200" stroke-linecap="round"/>
</svg>
```

Jangan memiringkan, memberi bayangan, mengganti warna, atau memisahkan atap dari huruf K.

### Ikon lain

SVG yang ditulis langsung di komponen, tanpa paket ikon. Kotak 24 × 24, garis 2 px, warna `currentColor`. Ikon selalu ditemani teks, kecuali hati, tutup, chatbot, dan mode gelap; keempatnya wajib punya `aria-label`.

## Motion & Micro-interaction

Gerakan hanya menjelaskan perubahan atau menjawab sentuhan. Tidak ada yang bergerak sendiri, dan tidak ada yang berulang.

| Gerakan | Waktu | Dipakai untuk |
|---|---|---|
| `state-change` | 120 ms | Perubahan warna dan tombol yang ditekan |
| `icon-move` | 180 ms | Ikon di dalam tombol, latar tombol susunan |
| `pop` | 240 ms | Hati yang baru disimpan, jumlah filter, ikon mode gelap |
| `surface-enter` | 160 ms | Dropdown, rekomendasi, chatbot, dialog, pesan singkat muncul |
| `surface-exit` | 100 ms | Semuanya saat ditutup, kecuali pesan singkat, yang langsung hilang |

### Animasi tiap tombol

Semua tombol berubah warna saat disorot dan mengecil ke `scale(0.96)` saat ditekan. Selain itu, tombol tertentu punya satu gerakan kecil yang sesuai dengan fungsinya:

| Tombol | Disorot | Ditekan atau berubah |
|---|---|---|
| Masuk, tombol utama, biasa, dan berbahaya | Warna saja | Mengecil |
| Cari | Kaca pembesar membesar 12% dan bergeser 1 px | Mengecil |
| Lihat | Panah bergeser 4 px ke kanan | Mengecil |
| Filter | Latar `soft` | Panah berputar 180°; jumlah filter membesar lalu kembali |
| Pilihan di dalam filter | Latar `soft` | Warna berganti |
| Label filter aktif | Tanda ✕ berputar 90° | Mengecil |
| Grid dan Daftar | Warna saja | Latar yang aktif bergeser ke pilihan baru; kartu muncul perlahan |
| Hati | Ikon membesar 10% | Ikon membesar lalu kembali |
| Mode gelap | Ikon berputar 18° | Ikon baru berputar masuk menggantikan yang lama |
| Chatbot | Ikon naik 2 px | Mengecil |

- Yang bergerak adalah **ikonnya**, bukan tombolnya, supaya sasaran klik tidak berpindah.
- Gerakan saat disorot hanya di dalam `@media (hover: hover)`. Di layar sentuh, keadaan disorot bisa tertinggal setelah jari diangkat.
- Gerakan tidak pernah menunda hasil. Filter dan halaman langsung diproses saat tombol ditekan.
- Cukup dengan `transition` CSS dan `element.animate()` bawaan browser, tanpa paket animasi.

### Aturan umum

- Hanya `opacity`, `transform`, dan warna yang boleh bergerak.
- Kerangka memuat diam, tidak berkilau.
- Foto tidak membesar saat disorot, dan tidak ada gambar yang berganti sendiri.
- Kalau `prefers-reduced-motion: reduce` aktif, semua durasi menjadi 0 dan tombol tidak mengecil.

**Debounce rekomendasi 250 ms** bukan gerakan, tetapi jeda sebelum bertanya ke server. Setiap huruf baru mengulang hitungannya. Jadi, mengetik "surabaya" dengan cepat hanya mengirim satu permintaan.

## Voice & Content Strategy

**Nada:** jelas, tenang, dan membantu. Kalimat pendek. Tanpa tanda seru dan tanpa bahasa iklan.

**Sapaan:** "kamu". Situs menyebut dirinya "RumahKu", tidak pernah "kami".

**Huruf besar:** hanya di awal kalimat dan nama. "Tambah properti", bukan "Tambah Properti".

**Istilah baku**

| Pakai | Jangan pakai |
|---|---|
| properti | listing, unit, hunian |
| dijual, disewa | for sale, disewakan |
| agen | broker, makelar |
| wishlist | favorit, simpanan |
| ulasan | review, testimoni |
| masuk, keluar, daftar | login, logout, register |
| tautan | link, URL |
| Filter | saringan |
| pemilik situs | admin, owner |

**Tombol** memakai kata kerja yang menyebut hasilnya: "Simpan perubahan", "Hapus foto". Jangan "OK", "Submit", atau "Ya". Saat bekerja, teksnya berubah menjadi "Mengirim…".

**Angka dan satuan**

| Hal | Format | Contoh |
|---|---|---|
| Harga di kartu | Disingkat, paling banyak 2 angka di belakang koma | `Rp 2,5 miliar`, `Rp 850 juta` |
| Harga di detail | Lengkap | `Rp 2.500.000.000` |
| Harga sewa | Selalu dengan periodenya | `Rp 8,5 juta/bulan`, `Rp 450 juta/tahun` |
| Harga per m² | Hanya yang dijual, selalu menyebut luas yang dipakai | `Rp 16,7 juta/m² tanah`, `Rp 14,7 juta/m² bangunan` |
| Luas | Spasi sebelum satuan | `1.000 m²` |
| Tanggal | Lengkap, tanpa nama hari | `2 Januari 2027` |
| Rating | Satu angka di belakang koma | `4,5 dari 5` |

Harga per m² dihitung dari luas tanah. Kalau luas tanahnya 0, seperti apartemen, dihitung dari luas bangunan. Fungsi yang sudah ada: `@src/format.ts`.

**Pesan**

| Keadaan | Isi | Contoh |
|---|---|---|
| Error | Apa yang salah dan apa yang bisa dilakukan | "Email ini sudah terdaftar." |
| Tidak terhubung | Sebab dan langkahnya | "Tidak bisa terhubung ke server. Periksa internetmu, lalu coba lagi." |
| Kosong | Apa yang seharusnya ada dan cara mengisinya | "Belum ada yang disimpan. Tekan ikon hati di sebuah properti untuk menyimpannya." |
| Tidak ada hasil | Saran untuk melonggarkan | "Tidak ada properti yang cocok. Coba kata lain atau hapus salah satu filter." |
| Berhasil | Apa yang sudah terjadi | "Perubahan tersimpan." |
| Konfirmasi | Pertanyaan yang menyebut namanya | "Hapus Villa Pemandangan Sawah Ubud?" |

Pesan teknis dari server tidak pernah ditampilkan. Terjemahannya ada di `@src/messages.ts`.

Footer selalu menyebut bahwa ini proyek portofolio dengan data contoh. Chatbot selalu menyebut bahwa jawabannya dibuat AI dan bisa keliru.

## Components

Keadaan yang berlaku untuk **semua** yang bisa ditekan, kecuali disebut lain:

| Keadaan | Tampilan |
|---|---|
| Disorot | Warna berubah dalam 120 ms; kursor tangan |
| Fokus keyboard | Garis luar 2 px `link`, berjarak 2 px. Di bagian atas beranda, garisnya `hero-focus` 3 px |
| Ditekan | Mengecil ke `scale(0.96)`, khusus tombol |
| Nonaktif | Kepekatan 60%, kursor terlarang, tidak bisa ditekan |
| Memuat | Nonaktif, dan teksnya menjelaskan yang sedang terjadi |

Komponen dasar ada di `@src/ui.tsx`, dan komponen properti di `@src/property.tsx`. Pakai ulang sebelum membuat yang baru.

### Header dan menu

- Tinggi 60 px, latar `surface`, garis bawah `card-line`. Tidak menempel saat digulir.
- Kiri: logo. Kanan: Cari properti, Agen, lalu menu sesuai peran (Wishlist, Properti saya, Pengajuan agen, Profil), tombol mode gelap, dan Masuk atau Keluar.
- Halaman yang sedang dibuka: teks `link` dengan garis bawah 2 px dan `aria-current="page"`.
- Di bawah 768 px, menunya masuk ke tombol "Menu" yang berubah menjadi "Tutup", dengan `aria-expanded`. Menu tertutup setelah halaman berganti. Tombol mode gelap dan Masuk atau Keluar tetap di luar menu.
- Selama sesi sedang diperiksa, tombol Masuk belum ditampilkan, supaya tidak berkedip.
- Tautan "Langsung ke isi" muncul saat mendapat fokus.

### Tombol mode gelap

Tombol ikon 44 × 44 px, bergambar bulan di mode terang dan matahari di mode gelap. `aria-label` menyebut hasilnya: "Pakai mode gelap" atau "Pakai mode terang".

### Bagian atas beranda

Gradasi biru di mode terang dan `surface` datar di mode gelap. Jaraknya 24 px atas dan bawah, berisi `h1` dan pencarian. Tingginya paling banyak 160 px di laptop, supaya properti tetap cepat terlihat. Tanpa foto dan tanpa gambar bergeser.

### Pencarian dan rekomendasi

- Input 48 px dengan latar `page` dan garis `field`, serta tombol Cari (`button-search`) di kanannya. Teks contoh: "Kota, daerah, atau tipe properti". Input tetap punya `aria-label`.
- Mencari di judul, alamat, kota, provinsi, tipe, dan kata "dijual" atau "disewa". Setiap kata harus cocok di salah satunya, jadi "rumah surabaya" menemukan rumah di Surabaya.
- Rekomendasi muncul setelah 2 huruf dan jeda 250 ms: paling banyak 4 **Kota** (dengan provinsi dan jumlah properti), lalu 4 **Properti** (dengan harga).
- Bagian yang cocok ditebalkan dengan warna `link`. Baris setinggi minimal 44 px.
- Memilih kota menjadikannya filter dan menghapus kata pencarian. Memilih properti membuka halaman detailnya.

| Tombol keyboard | Hasil |
|---|---|
| Panah bawah dan atas | Berpindah pilihan, berputar dari akhir ke awal |
| Enter | Membuka pilihan; kalau tidak ada yang dipilih, mencari teks yang diketik |
| Esc | Menutup rekomendasi tanpa menghapus teks |
| Tab | Menutup rekomendasi dan pindah ke tombol Cari |

| Keadaan | Tampilan |
|---|---|
| Memuat | Rekomendasi lama tetap tampil; tanpa ikon berputar |
| Kosong | "Tidak ada rekomendasi. Tekan Enter untuk tetap mencari." |
| Gagal | Rekomendasi tidak muncul, dan pencarian biasa tetap berfungsi |
| Jawaban terlambat | Diabaikan kalau teksnya sudah berubah atau pencarian sudah dijalankan |

Memakai pola ARIA *combobox*: `role="combobox"`, `aria-expanded`, `aria-controls`, dan `aria-activedescendant`. Fokus tetap di input.

### Bilah alat hasil

- Laptop, satu baris: jumlah properti dan tombol susunan di kiri, Urutkan dan **Filter di kanan**.
- HP, dua baris: jumlah dan tombol susunan, lalu Urutkan dan Filter.
- Jumlah properti memakai `role="status"`, supaya perubahannya dibacakan.

### Tombol susunan

Dua tombol menyatu, **Grid** dan **Daftar**, masing-masing dengan ikon dan teks. Awalnya Grid. Yang aktif berlatar `soft`, garis `link`, teks `link-hover`, dan `aria-pressed="true"`. Pilihan disimpan di `localStorage` dengan kunci `rumahku-susunan` dan berlaku juga di Wishlist dan profil agen.

### Urutkan

`<select>` bawaan: Pilihan dulu (awal), Terbaru, Harga terendah, Harga tertinggi. Langsung berlaku.

### Dropdown filter

- Tombol "Filter" dengan jumlah filter aktif dalam lingkaran `primary`. Kata pencarian tidak ikut dihitung, karena sudah terlihat di kolomnya.
- Panel selebar 400 px, rata kanan dengan tombolnya, dan tidak pernah keluar layar.
- Isi: Dijual atau disewa, Tipe, Status, Provinsi, Harga minimum, Harga maksimum.
- Pilihan berbentuk pil 44 px. Menekan pilihan yang aktif akan membatalkannya.
- Pilihan langsung berlaku. Harga berlaku setelah Enter atau pindah dari kolomnya. Panel tetap terbuka.
- Harga minimum yang lebih besar dari maksimum menampilkan pesan error di bawah kolomnya.
- Esc dan klik di luar menutup panel. Setelah Esc, fokus kembali ke tombol Filter.
- Fokus tidak boleh hilang setelah memilih filter.

### Label filter aktif

Pil `soft` di bawah bilah alat, satu untuk setiap filter, misalnya "Disewa ✕". Menekannya menghapus filter itu. Nama untuk pembaca layar: "Hapus filter Disewa". Kalau ada dua atau lebih, tampil juga "Hapus semua". Tanpa filter, barisnya tidak memakan tempat.

### Kartu properti

Satu komponen dengan dua susunan. Urutan isinya sama:

1. Foto, dengan pita "Terjual" atau "Tersewa" kalau perlu, dan tombol hati di kanan atas
2. Tipe dan jenis penawaran ("Rumah dijual") dengan warna `kind`, lalu label "Pilihan" kalau ada
3. Judul, paling banyak dua baris
4. Kota dan provinsi, `muted`
5. Tanah, bangunan, kamar tidur, kamar mandi. Yang nilainya 0 tidak ditampilkan
6. Label sertifikat dan "Bisa ditawar"
7. Harga dan periode sewa, lalu harga per m² untuk yang dijual

| | Grid | Daftar |
|---|---|---|
| Foto | Di atas, 16:10 | Di kiri |
| Harga | Di dasar kartu, sejajar antar kartu | Kolom kanan, rata kanan; di HP di bawah isi |
| Label sertifikat dan nego | Tampil; disembunyikan di HP | Sama |
| Tombol "Lihat" | Tidak ada | Laptop saja |

- Seluruh kartu bisa ditekan lewat tautan di judulnya. Tombol hati tetap terpisah di atasnya.
- Disorot: garis kartu menjadi `link`. Kartu tidak terangkat.
- Foto tidak ada: kotak `soft` bertuliskan "Belum ada foto".
- Foto gagal dimuat: sama seperti tidak ada foto.

### Kerangka memuat

- Muncul hanya saat pertama kali memuat: 8 kartu abu-abu `soft` dengan ukuran yang sama persis dengan kartu aslinya.
- Saat filter diganti, hasil lama **tetap tampil** dengan kepekatan 60% sampai hasil baru datang. Daftar tidak boleh hilang dan halaman tidak boleh melompat.
- Halaman lain memakai teks "Memuat…" di dalam ruang yang tingginya sudah dipesan.

### Pembagi halaman

"Sebelumnya", "Halaman 2 dari 5", "Berikutnya". Tombol di ujung nonaktif. Di HP, nomor halamannya di atas kedua tombol. Tidak tampil kalau hanya satu halaman. Setelah berpindah, layar kembali ke atas hasil.

### Galeri foto

Satu foto besar dan deretan foto kecil di bawahnya. Yang dipilih bergaris 3 px `link` dan `aria-pressed="true"`. Dengan satu foto, deretannya tidak ditampilkan. Deretan yang panjang digulir ke samping di dalam kotaknya sendiri.

### Denah ukuran

Gambar yang membandingkan luas bangunan dengan tanahnya, berskala. Bangunan berwarna `primary`, tanah `soft` bergaris putus-putus `link`. Selalu dengan angka di sampingnya dan keterangan bahwa bentuknya bukan bentuk asli. Ini ciri khas RumahKu, jadi jangan dihilangkan.

### Kartu harga dan kontak agen

- Urutan: pita status kalau tidak tersedia, harga lengkap, "Harga bisa ditawar" atau "Harga tetap", tombol hati, nama agen, kantor, tombol telepon.
- Di laptop menempel 24 px dari atas saat digulir. Di HP berada di atas deskripsi.
- Tombol telepon adalah `tel:` dan menampilkan nomornya.
- Chatbot tidak boleh menutupi tombol telepon.

### Tombol hati

Lingkaran 44 px, latar `surface`, garis `line`. Kosong bergaris `ink`, tersimpan terisi `error`. Memakai `aria-pressed` dan `aria-label` "Simpan [judul] ke wishlist". Pengunjung yang belum masuk dibawa ke halaman Masuk, lalu kembali. Hasilnya diberitahukan lewat pesan singkat.

### Ulasan dan bintang

- Judul dengan rata-rata: "Ulasan (4,5 dari 5)". Setiap ulasan berisi nama, bintang, tanggal, dan komentar.
- Bintang terisi berwarna `star`, kosong `line`, dengan `aria-label` "4 dari 5 bintang".
- Memilih bintang: lima tombol radio 44 px berisi angka. Yang dipilih berlatar `badge` dengan teks `on-badge`.
- Satu orang satu ulasan. Yang sudah mengulas melihat formulir "Ubah ulasanmu".

### Tombol

| Jenis | Tampilan | Dipakai untuk |
|---|---|---|
| Utama | Latar `primary` | Satu tindakan terpenting di tiap panel |
| Cari | Latar `search` | Hanya tombol Cari di bagian atas beranda |
| Biasa | Latar transparan, garis `field` | Tindakan lain |
| Berbahaya | Seperti biasa, teks `error` | Menghapus dan membatalkan; selalu dengan konfirmasi |
| Tautan | Teks `link` bergaris bawah | Berpindah halaman di dalam kalimat |

Tinggi minimal 44 px. Yang berpindah halaman adalah `<a>`, dan yang melakukan sesuatu adalah `<button>`.

### Input, pilihan, dan centang

- Label selalu di atas dan selalu terlihat. Teks contoh bukan pengganti label. Warnanya `muted`, bukan abu-abu bawaan browser, yang terlalu redup di mode gelap.
- Tinggi 44 px, latar `surface`, garis `field`. Kotak teks panjang mulai dari 4 baris.
- Petunjuk di bawah input, `body-sm` `muted`, terhubung dengan `aria-describedby`.
- Pilihan memakai `<select>` bawaan. Centang berukuran 20 px dengan `accent-color` `primary`, dan seluruh barisnya bisa ditekan.
- Error: garis `error` 2 px dan pesan di bawahnya.
- Yang boleh kosong ditandai "(boleh kosong)". Yang wajib tidak ditandai.

### Form

- Satu kolom di HP, dua kolom di laptop untuk formulir properti.
- Tombol kirim nonaktif selama mengirim, supaya tidak terkirim dua kali.
- Error dari server tampil tepat di atas tombol dengan `role="alert"`. Isian tidak dihapus.
- Kolom yang tidak relevan disembunyikan. Contohnya, tanah tidak punya jumlah lantai.

### Dialog konfirmasi

Memakai `<dialog>` bawaan, paling lebar 448 px. Berisi pertanyaan, pesan error kalau gagal, lalu "Batal" dan tombol tindakannya. Teks tombol sama dengan tombol yang membukanya. Hanya untuk tindakan yang tidak bisa dibatalkan atau berdampak pada orang lain. Esc berarti batal.

### Pesan singkat

Satu pesan di tengah bawah, selama 4 detik, latar `ink` dengan teks `surface`, dan `role="status"`. Untuk hasil yang tidak terlihat di halaman. Error di formulir tidak memakai ini, karena pesannya akan hilang sebelum sempat dibaca.

### Chatbot

- Tertutup: tombol bulat 56 px di kanan bawah, 16 px dari tepi, `aria-label` "Tanya chatbot".
- Terbuka: panel 384 × 544 px. Di HP selebar layar dan setinggi 80%.
- Isi: peringatan bahwa jawabannya dibuat AI, tiga contoh pertanyaan, percakapan, lalu kolom tulis.
- Pesan pengunjung di kanan dengan latar `primary`, jawaban di kiri dengan latar `soft`. Lebarnya paling banyak 85%.
- Memuat: "Mencari jawaban…". Gagal: pertanyaannya kembali ke kolom tulis, dengan pesan error di atasnya.
- Esc menutup, dan fokus kembali ke tombolnya.
- Tidak tampil di halaman formulir (Masuk, Daftar, Profil, Properti saya), karena akan menutupi isian.

### Panel, pesan kosong, dan masalah

- **Panel:** latar `surface`, garis `card-line`, sudut 8 px, dengan judul `headline-md`.
- **Pesan kosong:** kotak bergaris putus-putus `field`, teks di tengah, dengan satu langkah berikutnya.
- **Masalah:** pesan di tengah dengan tombol "Coba lagi", dan `role="alert"`. Tombolnya tidak ada kalau mengulang tidak akan membantu, misalnya data memang tidak ditemukan.

### Footer

Latar `soft`, garis atas `line`, teks `body-sm` `muted`: keterangan proyek portofolio, data contoh, dan sumber foto. Jarak bawahnya 96 px, supaya tidak tertutup tombol chatbot. Isi halaman selalu minimal setinggi layar, jadi footer tidak melompat saat halaman dimuat.

### Aksesibilitas

- Semua kontras mengikuti tabel di bagian Colors, di kedua mode.
- Area sentuh minimal 44 × 44 px, kecuali tautan di dalam kalimat.
- Semua fungsi bisa dipakai dengan keyboard, dan fokus selalu terlihat.
- Satu `h1` di setiap halaman, dan tingkat judul tidak dilompati.
- Foto sampul di kartu memakai `alt` kosong, karena judulnya sudah ada di sebelahnya. Foto galeri punya `alt`.
- Perubahan tanpa pindah halaman diumumkan dengan `role="status"`, dan error dengan `role="alert"`.
- Bahasa halaman `lang="id"`, dan setiap halaman punya judul sendiri: "Wishlist | RumahKu".
- Halaman tetap bisa dipakai saat diperbesar 200%.

## Do's and Don'ts

**Lakukan**

- Jadikan harga teks paling menonjol di kartu, karena itu yang pertama dibandingkan.
- Tampilkan hanya data yang benar-benar dikirim API.
- Pakai nama token, bukan kode warna, supaya mode gelap ikut benar.
- Pakai elemen bawaan browser lebih dulu: `<dialog>`, `<details>`, `<select>`.
- Periksa setiap perubahan di lebar 390 px dan 1366 px, di mode terang dan gelap.
- Ubah file ini lebih dulu kalau aturannya perlu berubah, baru kodenya.

**Jangan**

- Jangan membuat promo, diskon, hitung mundur, "sisa 1 unit", atau "dilihat 20 orang". Datanya tidak ada, jadi itu mengarang.
- Jangan menulis harga sewa tanpa periodenya. Rp 450 juta per tahun akan terlihat seperti harga jual.
- Jangan menulis harga per m² tanpa "tanah" atau "bangunan". Angkanya bisa berbeda jauh.
- Jangan memakai kuning untuk teks, tautan, atau garis fokus di latar terang.
- Jangan memakai lebih dari satu tombol utama dalam satu panel.
- Jangan memakai `primary` untuk teks. Di mode gelap kontrasnya tidak cukup; pakai `link`.
- Jangan memakai latar biru, gradasi, atau garis bercahaya di mode gelap.
- Jangan menggerakkan tombol terus-menerus untuk menarik perhatian.
- Jangan menyampaikan sesuatu hanya dengan warna.
- Jangan menyembunyikan hasil lama sebelum hasil baru datang.
- Jangan menambah paket komponen, ikon, atau animasi untuk hal yang cukup dengan CSS.
- Jangan memakai logo, nama, foto, atau font berbayar milik ITS, Traveloka, tiket.com, atau pihak lain.
