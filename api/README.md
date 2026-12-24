# OmahKu API (Go Backend)

Backend REST API untuk aplikasi manajemen keluarga **OmahKu**, dibangun dengan Go (Fiber + pgx/v5 + sqlc).

## 🚀 Fitur & Kemampuan

- **Performa Tinggi**: Ditulis dengan Go & Fiber, latensi < 50ms dan penggunaan memori sangat hemat (~20-30MB).
- **PostgreSQL Native (pgx/v5)**: Koneksi langsung ke Supabase PostgreSQL tanpa ORM overhead.
- **Type-safe SQL (sqlc)**: Kueri SQL teruji di `sql/queries/`.
- **Dual Authentication**:
  - Validasi Supabase JWT token (`Authorization: Bearer <token>`).
  - Cookie testing account `omah_session` untuk kemudahan development lokal.
- **Modul Terintegrasi**:
  - Keuangan (Transaksi, Dompet, Kategori, Anggaran).
  - Tagihan Berkala & Tabungan.
  - Kalender & iCal Feed (`/api/ical/:token`).
  - Tugas Rumah Tangga & Pengingat.
  - Kondangan (Pencatatan, Preview Import Excel/CSV, Ekspor).
  - Brankas Dokumen & Aset/Servis Kendaraan.
  - Meal Planner & Daftar Belanja.
  - Integrasi Notifikasi (Telegram Webhook & WAHA).
  - Pemindaian Struk AI (Gemini Vision Proxy).
  - Cron Automation & Supabase Keepalive (`/api/cron/daily`).

---

## 🛠️ Persyaratan

- Go 1.23+ (opsional jika menggunakan Docker)
- Docker & Docker Compose (jika tidak menginstal Go secara lokal)
- PostgreSQL database (Supabase)

---

## 💻 Menjalankan Secara Lokal

### Opsi 1: Menggunakan Go Langsung

1. Salin konfigurasi environment:
   ```bash
   cp .env.example .env
   ```
2. Isi nilai `DATABASE_URL` di `.env`.
3. Jalankan server:
   ```bash
   go run cmd/server/main.go
   ```
   Server akan aktif di `http://localhost:8080`.

### Opsi 2: Menggunakan Docker Compose

Jika Go belum terpasang di komputer:
```bash
docker compose up --build
```

---

## 🗄️ Kompilasi SQL dengan sqlc

Untuk mengenerate Go code dari `sql/queries/*.sql`:
```bash
# Install sqlc jika belum ada:
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Generate:
sqlc generate
```

---

## 📡 Daftar Endpoint Utama

| Domain | Method | Endpoint | Deskripsi |
|---|---|---|---|
| **Health** | `GET` | `/health` | Health check server |
| **Cron** | `GET` | `/api/cron/daily` | Supabase keepalive & check notifikasi |
| **iCal** | `GET` | `/api/ical/:token` | Kalender rumah tangga RFC 5545 |
| **Webhook** | `POST` | `/api/webhook/telegram` | Webhook bot Telegram |
| **Dashboard** | `GET` | `/api/dashboard/summary` | Ringkasan saldo, cashflow & transaksi |
| **Transaksi** | `GET, POST, DELETE` | `/api/transactions` | CRUD mutasi transaksi |
| **Dompet** | `GET, POST, DELETE` | `/api/wallets` | Manajemen dompet & rekening |
| **Kategori** | `GET, POST, PATCH` | `/api/categories` | Kategori pemasukan & pengeluaran |
| **Anggaran** | `GET, POST` | `/api/budgets` | Batas anggaran & monitoring spending |
| **Tagihan** | `GET, POST, PATCH, DELETE` | `/api/bills` | Tagihan berkala & tanda bayar |
| **Tabungan** | `GET, POST, PATCH, DELETE` | `/api/savings` | Target dana impian & setoran |
| **Belanja** | `GET, POST, PATCH, DELETE` | `/api/shopping` | Realtime shopping checklist |
| **Tugas** | `GET, POST, PATCH, DELETE` | `/api/tasks` | Pembagian tugas rumah tangga |
| **Pengingat** | `GET, POST, DELETE` | `/api/reminders` | Pengingat tanggal penting & berkala |
| **Aset** | `GET, POST, DELETE` | `/api/assets` | Manajemen aset & riwayat servis |
| **Kondangan** | `GET, POST, DELETE` | `/api/kondangan` | Catatan amplop hajatan |
| | `POST` | `/api/kondangan/preview` | Preview validasi baris import CSV/Excel |
| | `POST` | `/api/kondangan/import` | Eksekusi import massal kondangan |
| **Brankas** | `GET, POST, DELETE` | `/api/vault` | Dokumen & masa berlaku sertifikat |
| **Meal Plan** | `GET, POST, PATCH, DELETE` | `/api/meals` | Menu harian keluarga |
| **Ekspor** | `GET` | `/api/export/csv` | Ekspor riwayat transaksi ke CSV |
| | `GET` | `/api/export/kondangan` | Ekspor data kondangan ke CSV |
| **Receipt AI** | `POST` | `/api/receipt/scan` | Parsing struk belanja via Gemini Vision |
