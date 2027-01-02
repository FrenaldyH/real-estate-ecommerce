# RumahKu — Platform Properti Online

[![CI](https://github.com/FrenaldyH/real-estate-ecommerce/actions/workflows/ci.yml/badge.svg)](https://github.com/FrenaldyH/real-estate-ecommerce/actions/workflows/ci.yml)

Situs untuk mencari properti yang dijual atau disewa. Agen memasang properti, pengguna menyimpan dan mengulasnya, dan chatbot menjawab pertanyaan dari data situs.

Ini proyek portofolio. Semua properti, agen, dan nomor telepon di dalamnya adalah data contoh.

## Fitur

- Pencarian dengan gabungan saringan kota, provinsi, tipe, status, harga, dan jenis penawaran, lengkap dengan urutan dan halaman
- Tiga peran: pengguna, agen, dan pemilik situs. Agen baru bisa memasang properti setelah disetujui pemilik situs
- Agen mengelola data, foto (lewat tautan), dan fasilitas propertinya sendiri
- Wishlist, ulasan, dan rating
- Chatbot RAG: pertanyaan dicocokkan dengan pgvector, lalu dijawab Gemini hanya dari teks yang ditemukan. Pengetahuannya ikut berubah setiap kali properti berubah

## Teknologi

| Bagian | Teknologi |
|---|---|
| API | Go 1.26, Gin, GORM, JWT |
| Database | PostgreSQL 16 dengan pgvector |
| Chatbot | Gemini (`gemini-3.5-flash-lite`, `gemini-embedding-2`) |
| Web | React 19, TypeScript, Vite, Tailwind CSS 4 |
| Server | Docker Compose, Caddy |

## Menjalankan dengan Docker

```bash
cp .env.example .env
# isi JWT_KEY dengan hasil: openssl rand -hex 32
docker compose up --build
```

Buka http://localhost:3000. Database yang masih kosong diisi 12 properti contoh. Data yang sudah ada tidak pernah diubah.

- **Akun contoh:** isi `SEED_PASSWORD` di `.env` sebelum menjalankan yang pertama kali, lalu masuk sebagai `budi_santoso` (pengguna) atau `andi_wijaya` (agen). Kalau dibiarkan kosong, password akun contoh dibuat acak.
- **Akun pemilik situs:** `docker compose exec api ./server create-owner`
- **Chatbot:** isi `GEMINI_API_KEY`. Tanpa kunci, bagian lain situs tetap berjalan.

## Mengembangkan tanpa Docker

Perlu Go 1.26, Node 24, dan PostgreSQL dengan [pgvector](https://github.com/pgvector/pgvector).

```bash
go run ./cmd                              # API di http://localhost:8080
cd web && npm install && npm run dev      # web di http://localhost:5173
```

Vite meneruskan `/api` ke API. Kalau API memakai alamat lain, jalankan dengan `API_URL=http://localhost:9000 npm run dev`.

## Struktur

```
cmd/                  server, create-owner, dan eval-chatbot
config/               koneksi database, migrasi, data contoh
routes/               daftar route dan test API
internal/
  handler/            membaca request dan menulis response
  service/            aturan bisnis dan chatbot
  repository/         query database
  model/, dto/        tabel, bentuk request dan response
  middleware/         login, peran, batas permintaan
  chateval/           40 pertanyaan evaluasi chatbot
pkg/                  Gemini, JWT, hash, logger, response
web/                  aplikasi web; aturan tampilannya di web/DESIGN.md
deploy/               pemasangan di server
docs/                 skema database
```

## Test

```bash
docker run -d --rm --name rumahku-test -e POSTGRES_PASSWORD=test -e POSTGRES_DB=realestate_test \
  -p 127.0.0.1:55432:5432 pgvector/pgvector:pg16

export TEST_DATABASE_URL="host=127.0.0.1 port=55432 user=postgres password=test dbname=realestate_test sslmode=disable"
go test -race ./...
cd web && npm test && npm run build
```

Test API mengosongkan semua tabel, jadi nama databasenya wajib mengandung `_test`. Tanpa `TEST_DATABASE_URL`, test itu dilewati. Gemini diganti klien tiruan, jadi test tidak memakai kuota.

**Evaluasi chatbot** memakai Gemini sungguhan dan data contoh:

```bash
go run ./cmd eval-chatbot
```

Perintah ini mengajukan 40 pertanyaan, enam di antaranya memang tidak ada jawabannya, lalu menghitung berapa kali sumber yang benar ditemukan, fakta jawabannya benar, dan chatbot mengaku tidak tahu.

## API

Semua response berbentuk `{success, message, data, meta, error}`. Token dikirim lewat header `Authorization: Bearer <token>`.

| Method | Path | Keterangan | Akses |
|---|---|---|---|
| POST | /api/login | Masuk (10 kali per menit per IP) | Semua |
| POST | /api/user | Daftar akun (20 kali per menit per IP) | Semua |
| GET | /api/user/:username | Profil publik; lengkap untuk pemilik akun | Semua |
| PUT, DELETE | /api/user/:username, /api/user | Ubah atau hapus akun sendiri | Pengguna |
| GET | /api/property | Cari properti | Semua |
| GET | /api/property/suggest?q= | Rekomendasi kota dan properti saat mengetik (120 kali per menit per IP) | Semua |
| GET | /api/property/:id | Detail properti dan kontak agen | Semua |
| POST | /api/property | Pasang properti | Agen |
| PUT, DELETE | /api/property/:id | Ubah atau hapus properti | Agen pemilik |
| POST, DELETE | /api/property/:id/image[/:image_id] | Foto | Agen pemilik |
| POST, PUT, DELETE | /api/property/:id/facility[/:facility_id] | Fasilitas | Agen pemilik |
| GET | /api/property-type, /api/facility-type | Pilihan untuk formulir | Semua |
| GET, POST | /api/property/:id/review | Baca atau tulis ulasan | Semua, Pengguna |
| PUT, DELETE | /api/review/:property_id | Ubah atau hapus ulasan sendiri | Pengguna |
| GET, POST, DELETE | /api/wishlist[/:wishlist_id] | Wishlist | Pengguna |
| GET | /api/agent, /api/agent/top, /api/agent/:username | Agen yang disetujui | Semua |
| POST, DELETE | /api/agent | Ajukan diri atau berhenti jadi agen | Pengguna |
| PUT | /api/agent/:username | Ubah profil agen sendiri | Agen |
| GET | /api/agent/applications | Semua pengajuan | Pemilik situs |
| PUT | /api/agent/:username/status | Setujui atau tolak | Pemilik situs |
| POST | /api/ai/chat | Tanya chatbot (20 kali per menit per IP) | Semua |
| POST | /api/ai/reindex | Bangun ulang pengetahuan chatbot | Pemilik situs |

Saringan `GET /api/property`, semuanya bisa digabung:

| Parameter | Nilai |
|---|---|
| `q` | kata bebas; setiap kata harus ada di judul, alamat, kota, provinsi, tipe, atau `dijual`/`disewa` |
| `city`, `province` | sebagian nama |
| `type` | nama tipe, misalnya `Rumah` |
| `listing-type` | `dijual`, `disewa` |
| `status` | `available`, `sold`, `rented`, `inactive`, `all`; bawaannya semua kecuali `inactive` |
| `min`, `max` | harga |
| `agent` | ID agen |
| `sort` | `newest`, `price-asc`, `price-desc` |
| `page`, `limit` | bawaan 1 dan 12, `limit` paling besar 50 |

NIK dan email tidak pernah muncul di response publik. Nomor HP hanya ditampilkan untuk agen.

## Memasang di server

Perlu server Linux dengan Docker, port 80 dan 443 yang kosong, dan akses SSH.

```bash
deploy/deploy.sh nama-host-ssh
```

Skrip ini membangun image di laptop, mengirimnya lewat SSH, membuat kunci rahasia di server, lalu menyalakan semuanya. Tanpa domain, alamatnya `https://<IP>.sslip.io`; dengan domain, ubah `SITE_ADDRESS` di `~/rumahku/.env`. Jalankan skrip yang sama untuk memperbarui.

Setelah pemasangan pertama, di server:

```bash
cd ~/rumahku
nano .env                                             # isi GEMINI_API_KEY
docker compose up -d
docker compose exec api ./server create-owner
(crontab -l 2>/dev/null; echo '15 3 * * * $HOME/rumahku/backup.sh') | crontab -
```

Backup harian disimpan tujuh hari di `~/rumahku/backups`. Cara memulihkannya tertulis di [deploy/backup.sh](deploy/backup.sh).

Database yang dibuat sebelum indeks unik diubah perlu menjalankan [migration/partial-unique-indexes.sql](migration/partial-unique-indexes.sql) satu kali.

## Kontributor

| Nama | Peran |
|---|---|
| Frenaldy Bestabba Hasugian | Struktur proyek, model dan migrasi database, autentikasi JWT, CRUD user, agen, properti, wishlist, dan ulasan, chatbot RAG, test dan CI, frontend di `web/`, pemasangan di server |
| Dimas Setiaji | Backend: CRUD fasilitas properti, pembaruan peran agen, CORS dan persiapan deployment, data gambar contoh |
