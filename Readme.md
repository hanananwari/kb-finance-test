# 📘 KB Finance – Backend Test Assignment

# Setup environment
cp .env.example .env

# Install dependencies
go mod tidy

# Run with docker
docker-compose up -d

# Or run locally
go run ./cmd/api

# Run migrations
go run ./cmd/migrate

# Run tests
go test ./...
---

## 🎯 Tujuan Pengerjaan

Tujuan dari pembuatan aplikasi ini adalah untuk:

- Menerapkan **Clean Architecture menggunakan Golang**
- Menunjukkan kemampuan desain sistem backend yang **scalable dan maintainable**
- Mengelola **transaksi finansial dengan aman (concurrency-safe)**
- Menerapkan **autentikasi JWT**
- Menggunakan **Docker**, unit test, dan security scan

---

## 🧩 Ruang Lingkup Fitur

### 🔐 Autentikasi
- Registrasi user
- Login menggunakan JWT
- Refresh token
- Manajemen role user

### 👤 Manajemen Customer
- Menambahkan dan memperbarui data customer
- Validasi identitas customer (NIK, nama legal, gaji)
- Status aktif/nonaktif customer

### 💳 Manajemen Limit Kredit
- Penentuan limit berdasarkan tenor
- Perhitungan limit terpakai dan sisa limit
- Validasi limit sebelum transaksi dibuat

### 💸 Transaksi
- Pembuatan transaksi pembiayaan
- Handling transaksi secara concurrent
- Proses approval transaksi
- Riwayat transaksi per customer

---
## 🧱 Pendekatan Arsitektur

Aplikasi ini menggunakan **Clean Architecture**, dengan pemisahan layer sebagai berikut:

- **Entities** → Representasi objek bisnis inti
- **Repositories** → Abstraksi akses data
- **Services** → Logika domain
- **Handlers** → HTTP layer
- **Infrastructure** → Database, JWT, Logger

Pendekatan ini bertujuan agar:
- Mudah diuji (testable)
- Mudah dikembangkan
- Tidak bergantung pada framework tertentu

---

## 🗂️ Struktur Proyek

```text
kb-finance-test/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── domain/
│   │   ├── entities/
│   │   ├── repositories/
│   │   ├── services/
│   ├── handlers/
│   │   └── middleware/
│   ├── config/
│   ├── pkg/
│   └── seeds/
├── tests/
├── docker/
├── docker-compose.yml
├── Makefile
└── README.md

## Database
``` text
+-------------------+         +---------------------+         +----------------------+
|      users        |         |     customers       |         |   customer_limits    |
+-------------------+         +---------------------+         +----------------------+
| id (PK)           |<---+   | id (PK)             |<---+   | id (PK)              |
| username          |    |   | nik                 |    |   | customer_id (FK)     |
| email             |    |   | full_name           |    |   | tenor                |
| password_hash     |    |   | legal_name          |    |   | limit_amount         |
| role              |    |   | birth_place         |    |   | used_amount          |
| is_active         |    |   | birth_date          |    |   | remaining_amount     |
| last_login        |    |   | salary              |    |   | created_at           |
| created_at        |    |   | ktp_photo_url       |    |   | updated_at           |
| updated_at        |    |   | selfie_photo_url    |    +---|                      |
+-------------------+    |   | is_active           |        +----------------------+
                         |   | created_at          |
                         |   | updated_at          |
                         |   +---------------------+
                         |
                         |   +----------------------+
                         |   |     transactions     |
                         |   +----------------------+
                         +---| id (PK)              |
                         |   | contract_number      |
                         +---| customer_id (FK)     |
                         |   | tenor                |
                         +---| otr                  |
                         |   | admin_fee            |
                         |   | installment_amount   |
                         |   | interest_amount      |
                         |   | asset_name           |
                         |   | transaction_type     |
                         |   | status               |
                         |   | created_by (FK)      |
                         |   | approved_by (FK)     |
                         |   | created_at           |
                         |   | updated_at           |
                         |   +----------------------+
                         |
                         |   +----------------------+
                         |   |     audit_logs       |
                         +---| id (PK)              |
                         |   | user_id (FK)         |
                         |   | action               |
                         |   | table_name           |
                         |   | record_id            |
                         |   | old_values           |
                         |   | new_values           |
                         |   | ip_address           |
                         |   | user_agent           |
                         |   | created_at           |
                         |   +----------------------+
                         |
                         |   +----------------------+
                         |   |     rate_limits      |
                         +---| id (PK)              |
                             | ip_address           |
                             | endpoint             |
                             | request_count        |
                             | last_request         |
                             +----------------------+