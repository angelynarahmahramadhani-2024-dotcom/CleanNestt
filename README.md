# CleanNest — Backend REST API

Sistem Backend Manajemen Laundry (Kiloan, Satuan & Khusus) berbasis **Clean Architecture** menggunakan Go (Golang), GoFiber, PostgreSQL, dan Redis.

---

## Tim Pengembang & Pembagian Tugas
- **Angelyna Rahmah Ramadhani (434241006):** Domain Model, Skema Database 7 Tabel & Outbox, Koneksi PostgreSQL/Redis (`pgxpool`), & Repository
- **Nasywa Ashilah Fairuz Zahra (434241010):** Aturan Bisnis (`order_rules`), Service Layer, Keamanan (JWT/Bcrypt), Cache Redis, & Outbox Relay Worker
- **Fanny Rahmadinata (434241009 — Git Master):** Setup Fondasi, Config, Routing Fiber, Middleware (Logger/CORS/Auth/RBAC), Docker, & Merge PR

---

## Struktur Clean Architecture
Aplikasi mematuhi struktur Clean Architecture tanpa folder terpisah `controller/` atau `handler/` (endpoint HTTP berada pada method service di `*_service.go`, sedangkan aturan bisnis murni terisolasi di `*_rules.go`):

```text
cleannest/
├── main.go                       # Entry point aplikasi, worker outbox, & graceful shutdown
├── Dockerfile                    # Multi-stage Docker build untuk service backend
├── docker-compose.yml            # Orkestrasi service app, postgres, dan redis
├── app/
│   ├── model/                    # Layer 1: Entities & DTO Structs
│   ├── repository/               # Layer 3: Database Gateway (PostgreSQL pgxpool, TxManager & Outbox)
│   └── service/                  # Layer 2 (Rules/Use Cases) & Layer 3 (Service HTTP Methods)
├── config/                       # Layer 4: Konfigurasi app, env, & logger (slog + lumberjack)
├── database/                     # Layer 4: Koneksi PostgreSQL pool & Redis client
├── docs/                         # ERD, diagram status, & laporan rancangan sistem
├── helper/                       # Presenter (WebResponse), AppError, JWT, bcrypt, & validator
├── middleware/                   # Layer 4: HTTP Interceptors (Logger, CORS, Auth JWT, Role RBAC, JSON guard)
├── migrations/                   # Skrip DDL Database Migration (001 - 003)
├── route/                        # Layer 4: Routing HTTP Fiber & health check Postgres + Redis
└── worker/                       # Background worker (OutboxRelay -> Redis)
```

---

## Skema Basis Data PostgreSQL (`migrations/001` – `003`)
1. `001_init_schema.sql` : 7 tabel inti — `users` (Role: `admin`, `kasir`, `pelanggan`), `customers` (`user_id` nullable untuk *walk-in*), `services` (kategori `kiloan`/`satuan`/`khusus`, satuan `kg`/`pcs`/`m2`, `min_qty`), `orders`, `order_items` (*price snapshot*), `payments` (`tunai`/`transfer`/`qris`), `order_status_logs`, beserta foreign key, `CHECK` constraint, dan 11 index.
2. `002_outbox.sql` : Tabel `outboxes` & index pending untuk *Transactional Outbox Pattern* menuju Redis.
3. `003_seed_data.sql` : Seed awal 7 layanan laundry contoh (kiloan, satuan, dan khusus). *(Akun default `admin@cleannest.com` & `kasir@cleannest.com` di-seed otomatis saat startup via `SeedDefaultAccounts`).*

---

## Dokumentasi API & Daftar Endpoint

Dokumen rancangan sistem dan ERD lengkap tersedia di [`docs/LAPORAN_RANCANGAN_SISTEM.md`](docs/LAPORAN_RANCANGAN_SISTEM.md).

| No | Method | Endpoint | Hak Akses | Deskripsi |
| :---: | :--- | :--- | :--- | :--- |
| 1 | GET | `/` | Publik | Informasi status dan arsitektur API |
| 2 | GET | `/api/v1/health` | Publik | Cek kesehatan server, PostgreSQL, & Redis |
| 3 | POST | `/api/v1/auth/register` | Publik | Pendaftaran akun pelanggan baru |
| 4 | POST | `/api/v1/auth/login` | Publik | Login & perolehan token JWT |
| 5 | GET | `/api/v1/services` | Publik | Daftar layanan laundry aktif (cache Redis) |
| 6 | GET | `/api/v1/orders/track?code=` | Publik | Lacak status & riwayat cucian via kode pesanan |
| 7 | POST | `/api/v1/admin/cashiers` | Admin | Tambah akun kasir baru |
| 8 | GET | `/api/v1/admin/cashiers` | Admin | Daftar seluruh akun kasir |
| 9 | DELETE | `/api/v1/admin/cashiers/:id` | Admin | Hapus akun kasir |
| 10 | POST | `/api/v1/admin/services` | Admin | Tambah layanan laundry baru |
| 11 | PUT | `/api/v1/admin/services/:id` | Admin | Perbarui data & tarif layanan |
| 12 | DELETE | `/api/v1/admin/services/:id` | Admin | Hapus layanan laundry |
| 13 | GET | `/api/v1/admin/reports/daily` | Admin | Laporan pendapatan harian per metode bayar |
| 14 | GET | `/api/v1/admin/reports/monthly` | Admin | Laporan pendapatan bulanan per metode bayar |
| 15 | POST | `/api/v1/customers` | Kasir / Admin | Daftarkan pelanggan *walk-in* baru |
| 16 | GET | `/api/v1/customers` | Kasir / Admin | Daftar pelanggan dengan pagination |
| 17 | GET | `/api/v1/customers/:id` | Kasir / Admin | Detail data pelanggan |
| 18 | POST | `/api/v1/orders` | Kasir / Admin | Buat pesanan campuran (minimum qty, snapshot, & outbox) |
| 19 | GET | `/api/v1/orders` | Kasir / Admin | Daftar pesanan dengan filter status/pelanggan & pagination |
| 20 | PATCH | `/api/v1/orders/:id/status` | Kasir / Admin | Perbarui status cucian (`diterima` → `diproses` → `siap_diambil` → `selesai`) |
| 21 | POST | `/api/v1/orders/:id/cancel` | Kasir / Admin | Batalkan pesanan beserta alasan pembatalan |
| 22 | POST | `/api/v1/payments` | Kasir / Admin | Catat pembayaran (DP / pelunasan) & outbox event |
| 23 | GET | `/api/v1/payments/order/:orderId` | Kasir / Admin | Riwayat pembayaran suatu pesanan |
| 24 | GET | `/api/v1/customer/orders` | Pelanggan | Riwayat seluruh pesanan milik pelanggan yang login |
| 25 | GET | `/api/v1/orders/:id` | Semua role login | Detail lengkap pesanan (pelanggan hanya miliknya) |

---

## Cara Menjalankan Proyek

### Opsi 1: Menjalankan dari Nol dengan Docker Compose (Direkomendasikan)

**Prasyarat:** Docker & Docker Compose.

1. *(Opsional)* Salin `.env.example` menjadi `.env` jika ingin mengubah kredensial `ADMIN_EMAIL`/`ADMIN_PASSWORD` atau `JWT_SECRET` kustom:
   ```bash
   cp .env.example .env
   ```
   Tanpa file `.env` sekalipun, `docker compose up --build` tetap dapat berjalan langsung dengan nilai default development.

2. Build dan jalankan seluruh service (`postgres`, `redis`, dan `app`):
   ```bash
   docker compose up --build
   ```
   PostgreSQL akan otomatis mengeksekusi seluruh file migrasi `migrations/001`–`003` pada inisialisasi awal volume.

3. Verifikasi service berjalan:
   - Health check: `http://localhost:8080/api/v1/health` (`postgres: connected`, `redis: connected`)
   - Katalog layanan: `http://localhost:8080/api/v1/services`

4. Menghentikan container (atau reset database dari awal dengan menghapus volume):
   ```bash
   docker compose down
   # atau untuk reset database dan redis dari nol:
   docker compose down -v
   ```

---

### Opsi 2: Menjalankan Secara Lokal (`go run main.go`)

**Prasyarat:** Go 1.26+, PostgreSQL 15+, Redis 7+.

1. Salin file `.env.example` menjadi `.env`, lalu sesuaikan kredensial PostgreSQL, Redis, dan JWT (`DB_HOST=localhost`, `REDIS_ADDR=localhost:6379`):
   ```bash
   cp .env.example .env
   ```

2. Jalankan PostgreSQL & Redis (bisa lewat Docker untuk DB & Redis saja):
   ```bash
   docker compose up -d postgres redis
   ```
   Jika memakai PostgreSQL lokal sendiri (bukan container di atas), jalankan skrip SQL di folder `migrations/` secara berurutan dari `001` sampai `003`.

3. Jalankan server backend:
   ```bash
   go run main.go
   ```

4. Cek kesehatan server:
   ```bash
   curl http://localhost:8080/api/v1/health
   ```

---

## Menjalankan Unit Testing
```bash
go test -v -shuffle=on ./...
```
