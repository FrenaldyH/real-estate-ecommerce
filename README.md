# RumahKu — Platform Properti Online

[![CI](https://github.com/FrenaldyH/real-estate-ecommerce/actions/workflows/ci.yml/badge.svg)](https://github.com/FrenaldyH/real-estate-ecommerce/actions/workflows/ci.yml)

RumahKu adalah aplikasi web untuk jual beli dan sewa properti di Indonesia. Pengguna bisa mencari properti berdasarkan berbagai filter, agen bisa memposting listing, dan tersedia chatbot berbasis AI untuk membantu pertanyaan seputar properti.

Project ini terdiri dari dua bagian:

- **Backend** => REST API menggunakan Go + Gin, data disimpan di PostgreSQL
- **Frontend** => Antarmuka web menggunakan React + TypeScript + Vite

---

## Fitur

- Pencarian dan filter properti (kota, provinsi, tipe, harga, status, jenis listing)
- Autentikasi berbasis JWT dengan tiga role: User, Agent, Owner
- Agent dapat membuat, mengedit, dan menghapus listing properti beserta foto dan fasilitas
- Pengguna dapat menyimpan properti ke wishlist dan memberikan ulasan beserta rating
- Chatbot AI yang bisa menjawab pertanyaan seputar properti dan layanan platform
- Upload gambar properti via Cloudinary

---

## Teknologi

**Backend**

| Komponen | Teknologi |
|---|---|
| Bahasa | Go |
| Framework | Gin |
| ORM | GORM |
| Database | PostgreSQL + pgvector |
| Auth | JWT |
| AI | Google Gemini API |
| Deploy | Railway |

**Frontend**

| Komponen | Teknologi |
|---|---|
| Framework | React 18 + TypeScript |
| Build tool | Vite |
| Styling | Tailwind CSS |
| Routing | React Router 7 |
| Storage gambar | Cloudinary |
| Deploy | Vercel |

---

## Struktur Project

```
real-estate-ecommerce/       => Backend (repo ini)
  cmd/                       => Entry point aplikasi
  config/                    => Koneksi DB, migrasi, seeder
  internal/
    handler/                 => HTTP handler (controller)
    service/                 => Business logic
    repository/              => Query ke database
    model/                   => Struct model GORM
    dto/                     => Request & response struct
    middleware/               => Auth, role check
  routes/                    => Definisi semua route
  pkg/                       => Utilitas (JWT, logger, response, dsb)

real-estate-ecommerce_fe/    => Frontend (repo terpisah)
  src/app/
    pages/                   => Halaman-halaman utama
    components/              => Komponen UI yang reusable
    services/                => Fungsi fetch ke API backend
    context/                 => React context (auth, wishlist, toast)
```

---

## Menjalankan Secara Lokal

**Cara tercepat: Docker**

```bash
cp .env.example .env
# isi JWT_KEY dan GEMINI_API_KEY di .env
docker compose up --build
```

API berjalan di `http://localhost:8080`, lengkap dengan PostgreSQL + pgvector dan data contoh.

**Tanpa Docker**

Prasyarat: Go 1.26+ dan PostgreSQL dengan ekstensi [pgvector](https://github.com/pgvector/pgvector).

```bash
cp .env.example .env
# isi JWT_KEY dan GEMINI_API_KEY, lalu sesuaikan DB_*
go run ./cmd
```

> **Peringatan:** `APP_ENV=development` menghapus semua tabel dan mengisi ulang data contoh setiap kali server mulai. Jangan dipakai pada database yang datanya ingin disimpan.

**Frontend**

```bash
cd real-estate-ecommerce_fe
npm install

# Salin dan isi env
cp .env.example .env
# isi VITE_API_URL=http://localhost:8080

npm run dev
```

---

## Test

```bash
go test ./internal/... ./pkg/...   # tanpa database
```

Test API memakai PostgreSQL sungguhan dan mengosongkan semua tabel, jadi nama databasenya wajib mengandung `_test`:

```bash
docker run -d --rm --name rumahku-test -e POSTGRES_PASSWORD=test -e POSTGRES_DB=realestate_test \
  -p 127.0.0.1:55432:5432 pgvector/pgvector:pg16

export TEST_DATABASE_URL="host=127.0.0.1 port=55432 user=postgres password=test dbname=realestate_test sslmode=disable"
go test ./...
```

Tanpa `TEST_DATABASE_URL`, test API dilewati. Gemini selalu diganti klien tiruan, jadi test tidak memakai kuota. GitHub Actions menjalankan format, vet, test, dan build di setiap push ke `main` dan setiap pull request.

---

## Endpoint API Utama

| Method | Path | Keterangan | Auth |
|---|---|---|---|
| POST | /api/login | Login | - |
| POST | /api/user | Registrasi | - |
| GET | /api/user | Daftar user (data publik) | - |
| GET | /api/user/:username | Profil publik; profil lengkap hanya untuk pemilik akun | Opsional |
| PUT | /api/user/:username | Ubah profil sendiri | User |
| GET | /api/property | Daftar properti (mendukung satu filter) | - |
| GET | /api/property/:id | Detail properti | - |
| POST | /api/property | Buat listing baru | Agent |
| PUT | /api/property/:id | Ubah listing | Agent (pemilik) |
| DELETE | /api/property/:id | Hapus listing | Agent (pemilik) |
| POST | /api/property/:id/image | Tambah gambar (URL Cloudinary) | Agent (pemilik) |
| POST | /api/property/:id/facility | Tambah fasilitas | Agent (pemilik) |
| GET | /api/agent | Daftar agen | - |
| POST | /api/agent | Daftar sebagai agen | User |
| GET | /api/wishlist | Wishlist pengguna | User |
| POST | /api/wishlist | Tambah ke wishlist | User |
| POST | /api/property/:id/review | Buat ulasan | User |
| POST | /api/ai/chat | Chat dengan asisten AI (20 permintaan per menit per IP) | - |
| POST | /api/ai/reindex | Perbarui pengetahuan chatbot | Owner |

NIK dan email tidak pernah muncul di respons publik. Nomor HP hanya ditampilkan untuk agen.

Filter yang didukung di `GET /api/property`:

```
?city=Jakarta
?province=Bali
?type=Rumah
?status=available
?listing-type=dijual
?min=500000000&max=2000000000
```

---

## Deployment

| Layanan | Platform | Branch |
|---|---|---|
| Backend (Go) | Railway | main |
| Frontend (React) | Vercel | main |
| Database | Railway PostgreSQL | - |

Environment variable penting di Railway:

```
APP_ENV=production
FRONTEND_URL=https://your-vercel-url.vercel.app
JWT_KEY=your-secret-key
JWT_EXP=1440
GEMINI_API_KEY=your-key
```

Variabel `DB_*` juga wajib diisi; lihat [.env.example](.env.example).

Database yang dibuat sebelum indeks unik diubah perlu menjalankan [migration/partial-unique-indexes.sql](migration/partial-unique-indexes.sql) satu kali.

Environment variable penting di Vercel:

```
VITE_API_URL=https://your-railway-url.up.railway.app
VITE_CLOUDINARY_CLOUD_NAME=your-cloud-name
VITE_CLOUDINARY_UPLOAD_PRESET=your-preset
```

---

## Kontributor

| Nama | Peran di backend |
|---|---|
| Frenaldy Bestabba Hasugian | Struktur proyek, model dan migrasi database, autentikasi JWT, CRUD user, agen, properti, wishlist, dan ulasan, chatbot RAG, test dan CI |
| Dimas Setiaji | CRUD fasilitas properti, pembaruan peran agen, CORS dan persiapan deployment, data gambar contoh |

## Tantangan Selama Pengembangan
- Bug saat deploy
- Ketinggalan endpoint
- Penyimpanan dan pengkonversian image
