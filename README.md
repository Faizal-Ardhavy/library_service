# Asumsi Teknis — Ordent Library Service

Dokumen ini berisi asumsi-asumsi teknis untuk studi kasus layanan perpustakaan (backend) yang tidak diatur secara eksplisit oleh spesifikasi tugas.

## 1) Data & Entitas

- Sistem hanya memiliki 3 entitas utama: `users`, `books`, `borrowings`.
- `users` memiliki field `is_admin` (boolean) untuk membedakan admin vs non-admin.
- `books.stock` adalah jumlah stok yang tersedia untuk dipinjam.
- `borrowings` merepresentasikan satu transaksi peminjaman 1 buku oleh 1 user.

## 2) Autentikasi (Authentication)

- Login menggunakan email/username (diperlakukan sebagai email) + password.
- Password disimpan dalam bentuk hash bcrypt pada kolom `password_hash`.
- Setelah login berhasil, server mengembalikan JWT (Bearer token) untuk dipakai pada endpoint yang dilindungi.

## 3) Autorisasi (Authorization)

- Ada dua level akses: **admin** dan **user**.
- Aturan akses utama:
  - Admin boleh membuat buku (`POST /addBooks`).
  - Non-admin tidak boleh membuat buku.
  - User non-admin hanya boleh melihat/mengembalikan data borrowing miliknya sendiri.

## 4) Aturan Peminjaman & Pengembalian

- Meminjam buku (`POST /borrowingBook`) hanya dapat dilakukan oleh user yang sudah login (punya JWT).
- `user_id` untuk transaksi borrowing selalu diambil dari JWT (bukan dari request body) untuk mencegah pemalsuan.
- Saat peminjaman berhasil:
  - `books.stock` berkurang 1.
  - Row `borrowings` dibuat dengan status `borrowed`.
- Saat pengembalian (`PUT /returnBook`) berhasil:
  - Status borrowing menjadi `returned` dan `returned_at` diisi.
  - `books.stock` bertambah 1.
- Jika stok buku 0, peminjaman ditolak.
- `due_date`:
  - Bila tidak dikirim, default adalah `now + 7 hari`.
  - Bila dikirim, format harus RFC3339 (contoh: `2026-03-05T10:00:00Z`).

## 5) Endpoint & Format Request/Response

- API berbasis JSON.
- Endpoint login dan beberapa endpoint lain mengembalikan JSON.
- Untuk pengembalian (`PUT /returnBook`), ID borrowing dapat dikirim lewat:
  - query string `?id=...` **atau**
  - JSON body `{ "id": ... }`

## 6) Database, Migrasi, dan Seed

- DBMS yang digunakan: MySQL (kompatibel dengan MySQL 8.x).
- Migrasi SQL diletakkan pada folder `migrations/` dan dijalankan berurutan sesuai nama file.
- Seed awal menyediakan:
  - 1 admin + 3 user
  - 10 buku awal

## 7) Konfigurasi Aplikasi

- Aplikasi dikonfigurasi menggunakan file `.env` (teks), dengan contoh di `.env.example`.
- Variabel penting:
  - `APP_PORT`
  - `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`
  - `JWT_SECRET`, `JWT_EXPIRATION_HOURS`

## 8) Docker

- Untuk menjalankan 2 container (API + MySQL), digunakan:
  - `Dockerfile` untuk build & run API Go
  - `docker-compose.yml` untuk menjalankan MySQL dan API dalam 1 network
- Pada mode Docker Compose, host database untuk API adalah `DB_HOST=db` (nama service MySQL di compose).
- Folder `migrations/` dipasang ke `/docker-entrypoint-initdb.d` pada container MySQL agar schema + seed otomatis dijalankan saat database pertama kali dibuat.

## 9) Batasan / Scope

- Tidak ada fitur registrasi user via endpoint (akun disediakan lewat seed).
- Tidak ada fitur update/delete buku (hanya list + create).
- Tidak ada fitur denda (fine) atau perhitungan keterlambatan.
- Tidak ada refresh token; JWT berlaku sesuai `JWT_EXPIRATION_HOURS`.



# Ordent — Library Service (Go + MySQL)

Backend service sederhana untuk studi kasus perpustakaan: login (JWT), buku, peminjaman, dan pengembalian.

## Diagram Arsitektur

```mermaid
graph TD
  Client[Client: curl / browser] -->|HTTP JSON| API[Go API (net/http)]

  subgraph GoApp[Ordent Application]
    API --> H[handler/*]
    H --> MW[middleware/JWTAuth]
    H --> M[models/*]
    MW --> H
  end

  M -->|SQL| DB[(MySQL 8.4)]

  Env[.env / env vars] --> API
```

## Endpoint Documentation (Public)

- `GET /docs` (public)
  - Mengembalikan daftar endpoint yang tersedia dalam format JSON.

Contoh:
```bash
curl http://localhost:8080/docs
```

## Daftar Endpoint

Publik:
- `POST /login` — login dan dapatkan JWT
- `GET /books` — list semua buku
- `GET /docs` — dokumentasi endpoint

Butuh Bearer Token (JWT):
- `POST /addBooks` — tambah buku (admin only)
- `GET /myBorrowings` — list peminjaman user yang sedang login
- `POST /borrowingBook` — pinjam buku
- `PUT /returnBook` — kembalikan peminjaman (admin boleh semua; non-admin hanya miliknya)

## Cara Menjalankan (Docker)

### 1) Siapkan env

Copy contoh env:
```bash
cp .env.example .env
```

### 2) Build & run

```bash
docker compose up --build
```

- API akan tersedia di `http://localhost:8080`
- MySQL akan otomatis membuat schema + seed dari folder `migrations/` saat pertama kali container DB dibuat.

### 3) Stop

```bash
docker compose down
```

Kalau ingin reset database (hapus volume):
```bash
docker compose down -v
```

## Cara Menjalankan (Manual di Localhost)

### Prasyarat
- Go (sesuai `go.mod`)
- MySQL/MariaDB running

### 1) Siapkan env

```bash
cp .env.example .env
# lalu edit .env: DB_HOST, DB_USER, DB_PASSWORD, DB_NAME, JWT_SECRET, dll
```

### 2) Buat database & jalankan migrations

Masuk ke MySQL, lalu buat database:
```bash
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS library_db;"
```

Jalankan SQL migrations + seed (urut sesuai nama file):
```bash
mysql -u root -p library_db < migrations/001_create_users_table.sql
mysql -u root -p library_db < migrations/002_create_books_table.sql
mysql -u root -p library_db < migrations/003_create_borrowings_table.sql
mysql -u root -p library_db < migrations/004_seed_data.sql
```

### 3) Run API

```bash
go run main/main.go
```

API akan listen di port dari `APP_PORT` (default: 8080).

## Contoh Test Cepat (curl)

### Login
```bash
curl -i -X POST "http://localhost:8080/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"user1@ordent.local","password":"user123"}'
```

### Borrow book
```bash
TOKEN="PASTE_JWT_HERE"

curl -i -X POST "http://localhost:8080/borrowingBook" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"book_id":1,"due_date":"2026-03-05T10:00:00Z"}'
```

### Return borrowing
Kirim `id` via query:
```bash
curl -i -X PUT "http://localhost:8080/returnBook?id=1" \
  -H "Authorization: Bearer $TOKEN"
```

Atau kirim `id` via JSON body:
```bash
curl -i -X PUT "http://localhost:8080/returnBook" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"id":1}'
```
