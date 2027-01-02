# PPMS — Project Portfolio Management System
## Technical Documentation
**Version:** 1.1.0 (Phase 0–10 Complete)
**Last Updated:** July 2026

---

## Table of Contents

1. [Project Overview](#1-project-overview)
2. [Technology Stack](#2-technology-stack)
3. [Architecture](#3-architecture)
4. [Project Structure](#4-project-structure)
5. [Environment Setup](#5-environment-setup)
6. [Database](#6-database)
7. [Authentication & Authorization](#7-authentication--authorization)
8. [API Reference](#8-api-reference)
9. [Event Bus](#9-event-bus)
10. [File Storage (S3)](#10-file-storage-s3)
11. [Notification System](#11-notification-system)
12. [Reporting](#12-reporting)
13. [Audit Logging](#13-audit-logging)
14. [Frontend Architecture](#14-frontend-architecture)
15. [Deployment](#15-deployment)
16. [Testing](#16-testing)
17. [Known Limitations & Roadmap](#17-known-limitations--roadmap)

---

## 1. Project Overview

PPMS adalah aplikasi internal perusahaan untuk mengelola siklus hidup proyek dari tahap pengajuan hingga penyelesaian. Sistem mencakup:

- **Project Request & Approval Workflow** — pengajuan, review, revisi, approval oleh ADMIN
- **Project Management** — lifecycle project, anggota, milestone, task dengan progress tracking
- **Budget Management** — alokasi anggaran, pencatatan transaksi immutable dengan idempotency
- **File Management** — upload/download dokumen ke S3 dengan version tracking
- **Handover Management** — pencatatan pengiriman dan penerimaan dokumen fisik
- **Notification System** — notifikasi real-time berbasis event, dapat di-mute per tipe
- **Dashboard & Reporting** — ringkasan metrik, laporan PDF/Excel, global search
- **Portfolio View** — daftar project dengan filter/sorting, health status, ringkasan budget CAPEX/OPEX, pagu tahunan, dan Admin Direct Create
- **Import/Export** — menyalin project beserta relasinya lewat file JSON (ADMIN only)
- **Pengaturan Aplikasi** — nama, logo, ikon, warna, mata uang, format, dan zona waktu bisa diganti ADMIN tanpa mengubah kode
- **Audit Trail** — seluruh aktivitas penting tercatat dengan redaksi field sensitif

---

## 2. Technology Stack

| Layer | Technology |
|---|---|
| Backend Language | Go 1.27 |
| Backend Framework | Gin |
| ORM | GORM |
| Authentication | JWT (golang-jwt/jwt v5) |
| Password Hashing | bcrypt (cost 12) |
| Database | PostgreSQL 16 |
| Object Storage | S3 (development memakai S3 tiruan, MinIO) |
| PDF Generation | gofpdf (jung-kurt/gofpdf) |
| Excel Generation | excelize v2 (xuri/excelize) |
| Migration Tool | golang-migrate/migrate v4 |
| Logger | zerolog (rs/zerolog) |
| Frontend Framework | React 19 + TypeScript |
| Build Tool | Vite |
| UI Components | Shadcn/UI + Tailwind CSS |
| State Management | TanStack Query v5 |
| Form Validation | React Hook Form + Zod |
| Routing | React Router v7 |
| HTTP Client | Axios |
| Container | Docker + Docker Compose |
| Load Testing | k6 |

---

## 3. Architecture

### 3.1 High-Level Architecture

```
Browser (React SPA)
       │ HTTP/REST
       ▼
  Gin Backend (:8080 internal)
       │
       ├── PostgreSQL (data persistence)
       ├── S3 (file storage)
       └── In-Memory Event Bus (cross-domain notifications)
```

### 3.2 Architectural Pattern

PPMS menggunakan **Modular Monolith** dengan prinsip **Clean Architecture**:

```
Handler  →  Service  →  Repository  →  Database
  ↑           ↑
(HTTP)    (Business Logic + Event Publishing)
```

Setiap domain (`auth`, `user`, `project`, `task`, dst.) bersifat **mandiri** dalam packagenya sendiri, berkomunikasi antar-domain **hanya melalui interface kecil** (bukan import langsung ke struct konkret) atau **event bus** untuk menghindari circular dependency.

### 3.3 Permission System (Dua Layer)

**Layer 1 — System Role** (level aplikasi):
- `ADMIN` — akses penuh ke semua resource
- `USER` — bisa membuat request, berpartisipasi di project
- `VIEWER` — hanya membaca project yang diikutinya. Di dalam project selalu diperlakukan sebagai `OBSERVER`, apa pun role yang tersimpan; role itu berlaku lagi kalau akunnya kembali menjadi `USER`

**Layer 2 — Project Role** (level per-project):
- `PROJECT_MANAGER` — kelola project, member, milestone, task, budget, handover
- `MEMBER` — update task yang di-assign ke dirinya
- `OBSERVER` — read-only di dalam project, kecuali mengonfirmasi serah terima yang ditujukan kepadanya

**Urutan Evaluasi Permission:**
1. ADMIN Override → selalu lolos
2. Ownership Check → apakah resource milik user ini?
3. Project Membership Check → apakah user member aktif di project?
4. Project Role Check → apakah role user di project cukup?
5. Default Deny

---

## 4. Project Structure

### 4.1 Backend (`ppms-backend/`)

```
ppms-backend/
├── cmd/
│   ├── api/
│   │   └── main.go                    ← entry point, wiring semua dependency
│   └── migrate/
│       └── main.go                    ← migration runner (golang-migrate)
├── configs/
│   └── config.go                  ← load env vars ke struct Config
├── internal/
│   ├── database/
│   │   └── database.go            ← PostgreSQL connection + pool tuning
│   ├── middleware/
│   │   ├── auth.go                ← JWT validation, inject user_id/system_role ke context
│   │   ├── project_context.go     ← validasi project membership, inject project_role
│   │   ├── permission.go          ← RequireSystemRole & RequireProjectRole helpers
│   │   ├── rate_limit.go          ← in-memory rate limiter (IP & user based)
│   │   ├── cors.go                ← CORS configuration
│   │   └── security_headers.go    ← X-Content-Type-Options, X-Frame-Options, dll
│   ├── shared/
│   │   ├── errors/errors.go       ← error codes & AppError struct
│   │   ├── response/response.go   ← standar response envelope JSON
│   │   ├── image/image.go         ← unggah & kirim gambar (foto profil, logo, ikon)
│   │   └── logger/logger.go       ← zerolog initialization
│   ├── events/
│   │   ├── bus.go                 ← in-memory pub/sub event bus
│   │   └── notification_subscriber.go ← base subscribers (approved/rejected/assigned/sent)
│   ├── infrastructure/
│   │   ├── storage/storage.go     ← klien S3 (simpan, buka, hapus berkas)
│   │   └── membership/            ← MembershipChecker adapter (cross-domain, Phase 7)
│   └── domain/
│       ├── auth/                  ← login, logout, token rotation, session management
│       ├── user/                  ← CRUD user, assign role, soft delete/restore
│       ├── division/              ← CRUD division
│       ├── project_request/       ← draft, submit, review, revision history
│       ├── project/               ← lifecycle, member management, progress computation
│       ├── milestone/             ← CRUD, reorder, status, progress computation
│       ├── task/                  ← CRUD, assignment, comments, progress
│       ├── budget/                ← alokasi budget, immutable transactions
│       ├── attachment/            ← upload/download/version, ownership validation
│       ├── handover/              ← shipment & receipt recording
│       ├── notification/          ← creation, read status, preferences
│       ├── dashboard/             ← aggregation queries
│       ├── audit/                 ← write-once audit log
│       ├── reporting/             ← PDF & Excel generation
│       ├── search/                ← pg_trgm full-text search
│       ├── branding/              ← identitas, mata uang, format, dan zona waktu aplikasi
│       └── import_export/         ← export & import project lewat JSON, ADMIN only
├── migrations/
│   ├── 000001_init_schema.up.sql  ← semua 18 tabel + indexes
│   ├── 000001_init_schema.down.sql
│   ├── 000002_seed_admin.up.sql   ← seed admin awal (Email: admin@ppms.local)
│   ├── 000002_seed_admin.down.sql
│   ├── 000003_add_performance_indexes.up.sql   ← Phase 7: idx_users_system_role, idx_tasks_due_date
│   └── 000003_add_performance_indexes.down.sql
├── loadtest/
│   └── scenario.js                ← k6 load test (NFR-01: 100 concurrent, p95 <3s)
├── docs/
│   └── testing/
│       ├── e2e-checklist.md       ← acceptance criteria test checklist
│       └── soft-delete-checklist.md
├── go.mod
└── go.sum
```

Setiap domain mengikuti struktur internal yang sama:

```
internal/domain/<name>/
├── entity/      ← GORM model (tabel database)
├── dto/         ← request/response data transfer objects
├── errors/      ← domain-specific error variables
├── repository/  ← interface + implementasi GORM (akses database)
├── service/     ← business logic, validasi, event publishing
└── handler/     ← HTTP handler (binding request, panggil service, format response)
```

### 4.2 Frontend (`ppms-frontend/`)

```
ppms-frontend/
├── src/
│   ├── api/
│   │   └── axiosInstance.ts        ← axios dengan token interceptor + refresh logic
│   ├── components/
│   │   ├── ui/                     ← Shadcn/UI components (auto-generated)
│   │   ├── layout/
│   │   │   ├── DashboardLayout.tsx
│   │   │   ├── Sidebar.tsx
│   │   │   ├── Navbar.tsx
│   │   │   ├── NotificationBell.tsx
│   │   │   └── GlobalSearchBar.tsx
│   │   └── shared/
│   │       └── FileUploadCard.tsx   ← reusable component upload/list attachment
│   ├── features/                    ← per-domain feature modules
│   │   ├── auth/                   ← login, auth context, hooks
│   │   ├── users/
│   │   ├── divisions/
│   │   ├── project-requests/
│   │   ├── projects/
│   │   ├── milestones/
│   │   ├── tasks/
│   │   ├── budgets/
│   │   ├── attachments/
│   │   ├── handovers/
│   │   ├── notifications/
│   │   ├── dashboard/
│   │   ├── reporting/
│   │   ├── search/
│   │   ├── branding/               ← identitas aplikasi: pengaturan dan pemakaiannya
│   │   └── audit/
│   ├── routes/
│   │   ├── AppRouter.tsx           ← semua route definition
│   │   └── ProtectedRoute.tsx      ← route guard berdasarkan system_role
│   ├── i18n/                       ← kamus teks Indonesia dan Inggris
│   ├── lib/
│   │   ├── queryClient.ts          ← TanStack Query global config
│   │   ├── utils.ts
│   │   └── errorMessages.ts        ← mapping kode error → pesan dalam bahasa pengguna
│   ├── types/
│   │   └── index.ts                ← shared TypeScript types
│   └── main.tsx                    ← React entry point
├── Dockerfile                      ← dev: npm run dev
└── Dockerfile.prod                 ← prod: nginx multi-stage build
```

---

## 5. Environment Setup

### 5.1 Prerequisites

- Docker & Docker Compose v2.1+
- Go 1.27 (versi 1.21 ke atas mengunduhnya otomatis)
- Node.js 24
- golang-migrate CLI (opsional): `go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest` — hanya diperlukan jika ingin membuat migration baru via CLI; untuk menjalankan migration sudah ada `go run ./cmd/migrate`
- k6 (opsional, untuk load testing)

### 5.2 Environment Variables (Backend)

Salin `.env.example` ke `.env` dan isi nilainya:

```env
# Server
APP_ENV=development          # development | production
APP_PORT=8080
APP_NAME=ppms-backend

# Database
DB_HOST=postgres
DB_PORT=5432
DB_USER=ppms_user
DB_PASSWORD=change_me
DB_NAME=ppms_db
DB_SSLMODE=disable           # gunakan "require" di production

# JWT
JWT_ACCESS_SECRET=change_me_access_secret    # WAJIB GANTI di production
JWT_REFRESH_SECRET=change_me_refresh_secret  # WAJIB GANTI di production
JWT_ACCESS_EXPIRY_MINUTES=15
JWT_REFRESH_EXPIRY_DAYS=7

# S3 tiruan di Docker (development)
MINIO_ROOT_USER=minio_admin
MINIO_ROOT_PASSWORD=change_me_minio_secret

# S3 (wajib di production, atau saat backend dijalankan tanpa Docker)
S3_ENDPOINT=s3.ap-southeast-3.amazonaws.com   # tanpa https://
S3_REGION=ap-southeast-3
S3_BUCKET=ppms-attachments
S3_ACCESS_KEY=
S3_SECRET_KEY=
S3_USE_SSL=true                               # false hanya untuk S3 tiruan

# Bcrypt
BCRYPT_COST=12

# Email: OTP login 2FA, notifikasi, dan kegagalan backup
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=
SMTP_PASSWORD=
SMTP_FROM=PPMS <ppms@perusahaan.com>

# Alamat situs, dipakai untuk tautan di email notifikasi
FRONTEND_URL=http://localhost:5174

# Proxy yang header X-Forwarded-For-nya dipercaya (IP atau CIDR, dipisah koma)
TRUSTED_PROXIES=127.0.0.1,::1,172.16.0.0/12
```

Kalau `SMTP_USER` atau `SMTP_PASSWORD` kosong, tidak ada email yang terkirim. User yang mengaktifkan 2FA lalu tidak bisa login, karena kode OTP-nya dikirim lewat email. `SMTP_FROM` wajib berisi alamat yang diizinkan server SMTP. Nama pengirim di depan alamat itu tidak mengikuti pengaturan Identitas Aplikasi, jadi ganti juga di sini.

`TRUSTED_PROXIES` boleh tidak diisi; nilai di atas adalah bawaannya dan cocok untuk nginx di jaringan Docker compose. Ubah kalau jaringan Docker memakai rentang lain.

Dengan `docker compose up` biasa, `S3_*` tidak perlu diisi karena `docker-compose.yml` mengarahkan backend ke S3 tiruan. Kalau backend dijalankan dengan `go run`, isi `S3_ENDPOINT=localhost:9002`, `S3_USE_SSL=false`, serta `S3_ACCESS_KEY` dan `S3_SECRET_KEY` yang sama dengan `MINIO_ROOT_USER` dan `MINIO_ROOT_PASSWORD`. Variabel lama `MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET`, dan `MINIO_USE_SSL` tidak dibaca lagi.

Generate JWT secret yang aman untuk production:

```bash
openssl rand -base64 32
```

Selain `APP_ENV=development` dan `APP_ENV=test`, backend menolak start kalau secret masih lemah. `APP_ENV` yang tidak diisi sama sekali ikut dicek seperti production. Pesan error-nya menyebut env mana yang perlu diganti:
- `JWT_ACCESS_SECRET` dan `JWT_REFRESH_SECRET` minimal 32 karakter dan tidak boleh sama.
- `S3_SECRET_KEY` minimal 16 karakter, dan `S3_USE_SSL` tidak boleh `false`.
- Nilai bawaan kode (`secret`, `minioadmin`) dan nilai contoh dari `.env.example` (`change_me...`, `minio_admin`) ditolak.

### 5.3 Environment Variables (Frontend)

```env
VITE_API_BASE_URL=http://localhost:8081/api/v1
```

### 5.4 Development Quick Start

```bash
# 1. Clone & masuk ke root project
cd ppms

# 2. Salin environment variables
cp ppms-backend/.env.example ppms-backend/.env
echo "VITE_API_BASE_URL=http://localhost:8081/api/v1" > ppms-frontend/.env

# 3. Jalankan infrastruktur (PostgreSQL + S3 tiruan)
docker compose up -d postgres minio

# 4. Tunggu healthy, lalu jalankan semua migration (container sementara, backend belum perlu jalan)
docker compose run --rm backend ./migrate -direction up

# 5. Jalankan backend dan frontend
docker compose up -d backend frontend
```

Akses:
- **Frontend:** http://localhost:5174
- **Backend API:** http://localhost:8081/api/v1
- **Health Check:** http://localhost:8081/health
- **Readiness:** http://localhost:8081/ready
- **Konsol S3 tiruan:** http://localhost:9003

### 5.5 Default Admin Credentials

| Field | Value |
|---|---|
| Email | admin@ppms.local |
| Password | Admin@12345 |

> Setelah login pertama, admin langsung diarahkan ke halaman ganti password. Sebelum password diganti, semua endpoint selain `GET /me` dan `POST /auth/change-password` dibalas 403 `PASSWORD_CHANGE_REQUIRED`.

---

## 6. Database

### 6.1 Schema Overview

Tabel utama, dibagi per domain:

| Domain | Tabel |
|---|---|
| User & Auth | `users`, `divisions`, `user_sessions` |
| Project Request | `project_requests`, `project_request_revisions`, `project_request_approvals` |
| Project | `projects`, `project_members` |
| Milestone & Task | `milestones`, `tasks`, `task_assignees`, `task_comments` |
| Budget | `budgets`, `budget_transactions` |
| Storage & Handover | `attachments`, `handovers` |
| Notification | `notifications`, `notification_preferences` |
| Audit | `audit_logs` |
| Pengaturan | `app_settings` (selalu satu baris) |

### 6.2 Key Design Decisions

**Soft Delete:** Semua entity utama menggunakan soft delete (`deleted_at`, `deleted_by`). Query default selalu menyertakan `WHERE deleted_at IS NULL`.

**Optimistic Locking:** Semua tabel yang diubah user memiliki kolom `version INTEGER DEFAULT 1`. Update hanya berhasil jika `WHERE id = ? AND version = ?` cocok (FR-17.01). Jika `RowsAffected == 0`, kembalikan `ErrConflict`.

**Audit Log Immutability:** Tabel `audit_logs` tidak memiliki endpoint UPDATE atau DELETE. `old_data`/`new_data` selalu di-redact dari field sensitif (`password_hash`, `refresh_token_hash`, dll) sebelum disimpan.

**Budget Transaction Immutability:** `budget_transactions` tidak memiliki repository method Update/Delete. Kesalahan dikoreksi via transaksi `ADJUSTMENT` baru.

**Polymorphic Attachment:** Tabel `attachments` menggunakan `(entity_type, entity_id)` untuk menghubungkan ke berbagai entitas. Composite index `idx_attachments_entity` memastikan query tetap performant. Lampiran project request hanya bisa diubah saat `DRAFT` atau `REVISION_REQUESTED`; sejak dikirim lampirannya terkunci, juga untuk ADMIN (`INVALID_STATE_TRANSITION`).

**Akses per project:** Semua route `/projects/:id/...` melewati `ProjectContextMiddleware`. Project yang tidak ada atau sudah dihapus dibalas 404, termasuk untuk ADMIN. Untuk route dengan ID objek (`/milestones/:milestoneId`, `/tasks/:taskId`, `/budget/:budgetId`, `/handovers/:handoverId`, `/members/:memberId`), `ObjekMilikProject` memastikan objek itu milik project `:id`; objek milik project lain, termasuk yang sudah dihapus, dibalas 404. Route baru dengan pola ini cukup dipasang di grup yang sama.

Di frontend, tombol ubah di halaman project, task, milestone, budget, dan serah terima mengikuti hook `useProjectAccess` (`frontend/src/features/projects/hooks/`). Aturannya harus tetap sama dengan role di `cmd/api/main.go`.

Menghapus project (`DELETE /projects/:id`) ikut menandai milestone, task, budget, dan handover di dalamnya sebagai terhapus dalam satu transaksi, jadi dashboard, laporan, lampiran, dan pencarian tidak lagi menampilkan isinya.

**Idempotency:** Kolom `budget_transactions.idempotency_key` (UNIQUE) mencegah transaksi duplikat akibat retry atau double-click. Jika key sudah ada di budget yang sama, service mengembalikan transaksi yang ada tanpa insert baru. Key milik budget lain ditolak dengan `DUPLICATE_ENTRY`.

**Tanda jumlah transaksi:** client mengirim `EXPENSE` dan `REFUND` sebagai angka positif. `ADJUSTMENT` boleh positif (menambah pemakaian) atau negatif (mengurangi), asal bukan 0.

**Waktu dan tanggal:** Kolom waktu selalu berisi UTC, dan proses Go dipaksa memakai UTC saat koneksi database dibuat, jadi `TZ` di container tidak perlu diatur. "Hari ini" untuk tenggat, pengingat, health, dan tahun di kode project dihitung di zona perusahaan lewat fungsi database `company_today()`. Jangan memakai `CURRENT_DATE`.

### 6.3 Migration

```bash
# Jalankan semua migration yang pending (dalam container)
docker compose exec backend ./migrate -direction up

# Rollback migration terakhir
docker compose exec backend ./migrate -direction down -steps 1

# Buat migration baru (menggunakan standalone CLI)
migrate create -ext sql -dir migrations -seq <nama_migration>
```

### 6.4 Progress Calculation

- **Task Progress:** Input manual user (0–100). Task yang menjadi DONE otomatis bernilai 100, `completed_at` terisi, dan progress-nya tidak bisa diturunkan lagi. Task CANCELLED dikecualikan dari semua kalkulasi.
- **Milestone Progress:** `AVG(task.progress)` — hanya task yang statusnya bukan CANCELLED.
- **Project Progress:** `AVG(milestone.progress)` — hanya milestone yang statusnya bukan CANCELLED.

Kalkulasi ini dilakukan **on-the-fly** saat endpoint dipanggil (computed, bukan disimpan di database), kecuali `task.progress` yang memang disimpan.

`projects.health` juga disimpan. Nilainya dihitung ulang setiap kali project, milestone, atau task berubah, dan setiap jam untuk semua project berjalan supaya project yang melewati tenggat ikut berubah.

---

## 7. Authentication & Authorization

### 7.1 JWT Flow

```
Login → [access_token (15 menit)] + [refresh_token (7 hari)]
                                           │
                             Disimpan hash-nya di user_sessions
                                           │
                              Saat access_token expired:
                              POST /auth/refresh → token baru (rotation)
                              Refresh token lama langsung direvoke
```

Semua request ke endpoint protected harus menyertakan header:
```
Authorization: Bearer <access_token>
```

### 7.2 Refresh Token Rotation

Setiap kali refresh token digunakan, token tersebut langsung direvoke dan pasangan token baru diterbitkan. Ini mencegah replay attack jika token bocor.

Dua tab bisa mengirim refresh token yang sama hampir bersamaan. Hanya satu yang mendapat token baru. Token yang dirotasi kurang dari 30 detik lalu dibalas 200 tanpa cookie dan tanpa `data`, karena browser sudah menerima cookie dari tab yang menang. Sesudah 30 detik balasannya 401. Cookie hanya dihapus saat 401, jadi gangguan server tidak mengakhiri sesi.

**Versi token.** Kolom `users.token_version` naik saat password diganti atau semua perangkat dikeluarkan (`POST /auth/revoke-sessions`). Access token membawa versi itu di claim `ver`, dan setiap sesi di `user_sessions` mencatat versi saat dibuat. Access token atau refresh dengan versi lama langsung ditolak 401, tanpa menunggu 15 menit. Token tanpa claim `ver` (terbit sebelum fitur ini) dibaca sebagai versi 0. Login 2FA yang masih menunggu OTP juga mencatat versi ini, jadi `verify-otp` dan `resend-otp` ditolak 401 kalau password diganti, semua perangkat dikeluarkan, atau akun dinonaktifkan di antara kedua langkah login.

Peran sistem dan divisi dibaca dari database di setiap request, bukan dari isi token, jadi perubahan peran oleh admin langsung berlaku.

**Batas percobaan.** Dihitung per menit di memori; yang terlampaui dibalas `RATE_LIMITED` (429).

| Endpoint | Batas |
|---|---|
| `/auth/login` | 5 per email dan IP, 60 per IP |
| `/auth/resend-otp` | 5 per sesi OTP dan IP, dan ikut jatah 60 per IP di atas |
| `/auth/refresh` | 300 per IP |

Body request ke endpoint publik `/auth/*` dibatasi 16 KB.

### 7.3 Middleware Stack (per request)

```
Request
  → CORS Middleware
  → Security Headers Middleware
  → Rate Limiter (untuk endpoint tertentu)
  → Auth Middleware (validasi JWT, inject context)
  → Project Context Middleware (inject project_role, hanya untuk route /projects/:id/*)
  → RequireSystemRole / RequireProjectRole
  → Handler
```

### 7.4 Context Keys

Setelah Auth Middleware berjalan, nilai-nilai berikut tersedia di Gin context:

| Key | Type | Deskripsi |
|---|---|---|
| `user_id` | `uint64` | ID user yang sedang login |
| `system_role` | `string` | `ADMIN`, `USER`, atau `VIEWER` |
| `division_id` | `*uint64` | ID divisi user (bisa nil) |

Setelah Project Context Middleware (hanya route `/projects/:id/*`):

| Key | Type | Deskripsi |
|---|---|---|
| `project_id` | `uint64` | ID project dari URL param |
| `project_role` | `string` | `PROJECT_MANAGER`, `MEMBER`, `OBSERVER` (selalu untuk `VIEWER`), atau `ADMIN_OVERRIDE` |
| `project_member_id` | `uint64` | ID record di tabel project_members |

---

## 8. API Reference

### 8.1 Base URL

```
Development:  http://localhost:8081/api/v1
Production:   https://api.ppms.yourcompany.com/api/v1
```

### 8.2 Standard Response Format

**Success:**
```json
{
  "success": true,
  "data": { ... },
  "message": "optional success message"
}
```

**Paginated:**
```json
{
  "success": true,
  "data": [...],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 157
  }
}
```

**Error:**
```json
{
  "success": false,
  "code": "INSUFFICIENT_PROJECT_ROLE",
  "message": "insufficient project role permission"
}
```

Kalau ada isian yang ditolak, respons juga memuat `fields`. Frontend menyusun pesan untuk pengguna dari sini (`src/lib/errorMessages.ts`):
```json
{
  "success": false,
  "code": "VALIDATION_ERROR",
  "message": "invalid input",
  "fields": [{ "field": "name", "rule": "min_length", "param": "3" }]
}
```

Aturan isian ditulis di tag `validate` pada DTO dan dijalankan saat handler memanggil `ShouldBindJSON`.

### 8.3 Error Codes

| Code | HTTP Status | Deskripsi |
|---|---|---|
| `INSUFFICIENT_SYSTEM_ROLE` | 403 | System role tidak cukup |
| `INSUFFICIENT_PROJECT_ROLE` | 403 | Project role tidak cukup |
| `NOT_PROJECT_MEMBER` | 403 | Bukan member aktif project |
| `RESOURCE_NOT_OWNED` | 403 | Resource bukan milik user ini |
| `PROJECT_LOCKED` | 409 | Project terkunci untuk perubahan |
| `LAST_PM_PROTECTION` | 409 | PM terakhir tidak bisa dihapus/di-demote |
| `LAST_ADMIN_PROTECTION` | 409 | Admin aktif terakhir tidak bisa diturunkan atau dinonaktifkan |
| `INVALID_STATE_TRANSITION` | 400 | Transisi status tidak valid |
| `NOT_FOUND` | 404 | Resource tidak ditemukan |
| `VALIDATION_ERROR` | 400 | Data input tidak valid, lihat `fields` |
| `UNAUTHORIZED` | 401 | Token tidak ada, tidak valid, atau expired. Frontend memperbarui token otomatis saat menerima 401 |
| `CONFLICT` | 409 | Optimistic locking conflict (version mismatch), atau data sudah terdaftar kalau ada `fields` |
| `RATE_LIMITED` | 429 | Terlalu banyak request |
| `FILE_TOO_LARGE` | 400 | File melebihi 25MB |
| `UNSUPPORTED_FILE_TYPE` | 400 | MIME type tidak diizinkan |
| `DUPLICATE_ENTRY` | 409 | Idempotency key sudah dipakai di budget lain |
| `CSRF_INVALID` | 403 | Cookie `ppms_csrf_token` tidak ada atau tidak sama dengan header `X-CSRF-Token` |
| `PASSWORD_CHANGE_REQUIRED` | 403 | User masih memakai password awal dan wajib menggantinya lewat `POST /auth/change-password` |
| `INTERNAL_ERROR` | 500 | Server error |

### 8.4 Endpoint Summary

#### Auth (Public)
| Method | Path | Deskripsi |
|---|---|---|
| POST | `/auth/login` | Login, return access + refresh token |
| POST | `/auth/refresh` | Rotate refresh token |
| POST | `/auth/logout` | Revoke session |
| POST | `/auth/verify-otp` | Verify OTP untuk 2FA |
| POST | `/auth/resend-otp` | Resend OTP |

#### Auth (Protected)
| Method | Path | Deskripsi |
|---|---|---|
| POST | `/auth/change-password` | Ganti password, revoke semua sesi dan access token yang sudah terbit |
| POST | `/auth/revoke-sessions` | Revoke semua sesi dan access token yang sudah terbit |

#### Profile & Settings (Protected)
| Method | Path | Deskripsi |
|---|---|---|
| GET | `/me` | Ambil profil user |
| PUT | `/me` | Update profil user |
| GET | `/me/photo` | Foto profil milik sendiri |
| POST | `/me/photo` | Upload foto profil (JPG, PNG, atau WebP, maks 5 MB). Foto lama dihapus |
| POST | `/me/toggle-2fa` | Toggle 2FA |
| POST | `/me/toggle-email-notification` | Toggle email notification |
| PUT | `/me/language` | Pilih bahasa: `language` berisi `id`, `en`, atau kosong untuk mengikuti bahasa perusahaan |

#### Pengaturan Aplikasi
| Method | Path | Role |
|---|---|---|
| GET | `/branding` | Publik, karena dipakai halaman login |
| GET | `/branding/logo`, `/branding/icon` | Publik; 404 kalau belum diunggah |
| GET | `/admin/branding` | ADMIN. Isi `/branding` ditambah `currency_locked` |
| PUT | `/admin/branding` | ADMIN. `app_name`, `company_name`, `primary_color`, `currency`, `locale`, `timezone`, `language`; isian yang tidak dikirim tidak berubah |
| POST | `/admin/branding/logo`, `/admin/branding/icon` | ADMIN. Field `file` (JPG, PNG, atau WebP, maks 2 MB). Gambar lama dihapus |
| DELETE | `/admin/branding/logo`, `/admin/branding/icon` | ADMIN. Kembali ke bawaan |

`primary_color` berformat `#RRGGBB` dan ditolak kalau kontrasnya dengan teks putih di bawah 4,5:1.

| Isian | Nilai | Bawaan |
|---|---|---|
| `currency` | Kode ISO 4217, misalnya `USD` | `IDR` |
| `locale` | `id-ID`, `en-GB`, atau `en-US` | `id-ID` |
| `timezone` | Nama zona IANA, misalnya `Asia/Makassar` | `Asia/Jakarta` |
| `language` | `id` atau `en`; berlaku untuk user yang belum memilih bahasa sendiri | `id` |

Satu instalasi memakai satu mata uang, dan angkanya tidak pernah dikonversi. Karena itu `currency` ditolak (400, rule `locked`) setelah ada budget, pagu tahunan, atau request dengan estimasi biaya, termasuk yang hanya tersisa di riwayat revisi.

#### Division
| Method | Path | Role |
|---|---|---|
| GET | `/divisions` | Semua authenticated |
| GET | `/divisions/:id` | Semua authenticated |
| POST | `/divisions` | ADMIN |
| PUT | `/divisions/:id` | ADMIN |
| DELETE | `/divisions/:id` | ADMIN |

#### User Management
| Method | Path | Role |
|---|---|---|
| GET | `/users` | ADMIN |
| GET | `/users/:id` | ADMIN |
| POST | `/users` | ADMIN |
| PUT | `/users/:id` | ADMIN |
| PATCH | `/users/:id/role` | ADMIN; admin aktif terakhir tidak bisa diturunkan |
| DELETE | `/users/:id` | ADMIN; admin aktif terakhir tidak bisa dinonaktifkan |
| POST | `/users/:id/restore` | ADMIN |

#### Project Request
| Method | Path | Role |
|---|---|---|
| POST | `/project-requests` | USER, ADMIN |
| GET | `/project-requests` | USER (own only), ADMIN (all) |
| GET | `/project-requests/:id` | USER (owner), ADMIN |
| PUT | `/project-requests/:id` | USER (owner, DRAFT only) |
| DELETE | `/project-requests/:id` | USER (owner, DRAFT only) |
| POST | `/project-requests/:id/submit` | USER (owner) |
| POST | `/project-requests/:id/review` | ADMIN |
| POST | `/project-requests/:id/revise` | USER (owner) |
| GET | `/project-requests/:id/revisions` | USER (owner), ADMIN |
| GET | `/project-requests/:id/approvals` | USER (owner), ADMIN |

`POST /project-requests/:id/review` menerima body:

```json
{
  "action": "APPROVED",
  "comment": "Approved for execution",
  "project_manager_id": 12,
  "version": 3
}
```

`version` adalah versi request yang sedang dilihat ADMIN. Kalau request sudah berubah sejak itu, keputusan ditolak (409 `CONFLICT`) supaya isi yang belum dibaca tidak ikut disetujui. `POST /project-requests/:id/revise` juga wajib membawa `version`, dan riwayat revisi hanya tersimpan kalau revisinya berhasil.

`project_manager_id` wajib saat `action = APPROVED` dan harus menunjuk user aktif dengan system role `USER` atau `ADMIN`. `REQUEST_REVISION` mengubah request menjadi `REVISION_REQUESTED`, bukan `REJECTED`, sehingga revisi dan penolakan permanen tidak tertukar. Persetujuan dan project-nya disimpan dalam satu transaksi: kalau project gagal dibuat, request tetap `UNDER_REVIEW`. Setelah user mengirim revisi, request berstatus `REVISED` bisa direview ulang oleh ADMIN untuk disetujui, ditolak, atau diminta revisi lagi.

#### Project
| Method | Path | Role |
|---|---|---|
| GET | `/projects` | USER dan VIEWER (project yang diikuti), ADMIN (semua) |
| GET | `/projects/:id` | Member / ADMIN |
| PUT | `/projects/:id` | PROJECT_MANAGER / ADMIN |
| PATCH | `/projects/:id/status` | PROJECT_MANAGER / ADMIN |
| DELETE | `/projects/:id` | ADMIN (soft delete) |

#### Member Management
| Method | Path | Role |
|---|---|---|
| GET | `/projects/:id/members` | Member / ADMIN. Akun VIEWER tampil sebagai OBSERVER |
| GET | `/projects/:id/member-candidates` | PROJECT_MANAGER / ADMIN. ID dan nama user aktif yang belum menjadi anggota |
| POST | `/projects/:id/members` | PROJECT_MANAGER / ADMIN. Hanya ADMIN yang bisa menambah PROJECT_MANAGER, dan akun VIEWER hanya bisa menjadi OBSERVER. Anggota yang pernah dikeluarkan diaktifkan lagi dengan role baru |
| PATCH | `/projects/:id/members/:memberId/role` | PROJECT_MANAGER / ADMIN. Hanya ADMIN yang bisa mengangkat atau menurunkan PROJECT_MANAGER, dan akun VIEWER hanya bisa menjadi OBSERVER |
| DELETE | `/projects/:id/members/:memberId` | PROJECT_MANAGER / ADMIN |

#### Milestone
| Method | Path | Role |
|---|---|---|
| GET | `/projects/:id/milestones` | Member / ADMIN |
| POST | `/projects/:id/milestones` | PROJECT_MANAGER / ADMIN |
| PATCH | `/projects/:id/milestones/reorder` | PROJECT_MANAGER / ADMIN. Ditolak (404) kalau memuat milestone yang bukan milik project |
| PUT | `/projects/:id/milestones/:milestoneId` | PROJECT_MANAGER / ADMIN |
| PATCH | `/projects/:id/milestones/:milestoneId/status` | PROJECT_MANAGER / ADMIN |
| DELETE | `/projects/:id/milestones/:milestoneId` | PROJECT_MANAGER / ADMIN |

#### Task
| Method | Path | Role |
|---|---|---|
| GET | `/projects/:id/tasks` | Member / ADMIN |
| POST | `/projects/:id/tasks` | PROJECT_MANAGER / ADMIN. `milestone_id` harus milestone aktif di project yang sama |
| PUT | `/projects/:id/tasks/:taskId` | PROJECT_MANAGER / ADMIN |
| PATCH | `/projects/:id/tasks/:taskId/status` | PM / MEMBER (assigned only) |
| PATCH | `/projects/:id/tasks/:taskId/progress` | PM / MEMBER (assigned only) |
| POST | `/projects/:id/tasks/:taskId/assignees` | PROJECT_MANAGER / ADMIN. `user_ids` ditambahkan (harus PROJECT_MANAGER atau MEMBER aktif di project, bukan akun VIEWER), `remove_user_ids` dilepas |
| DELETE | `/projects/:id/tasks/:taskId` | PROJECT_MANAGER / ADMIN |
| GET | `/projects/:id/tasks/:taskId/comments` | Member / ADMIN |
| POST | `/projects/:id/tasks/:taskId/comments` | PM / MEMBER |

#### Budget & Transaction
| Method | Path | Role |
|---|---|---|
| GET | `/projects/:id/budget` | Member / ADMIN |
| POST | `/projects/:id/budget` | PROJECT_MANAGER / ADMIN |
| PUT | `/projects/:id/budget/:budgetId` | PROJECT_MANAGER / ADMIN |
| GET | `/projects/:id/budget/:budgetId/transactions` | Member / ADMIN |
| POST | `/projects/:id/budget/:budgetId/transactions` | PROJECT_MANAGER / ADMIN |

#### Handover
| Method | Path | Role |
|---|---|---|
| GET | `/projects/:id/handovers` | Member / ADMIN |
| POST | `/projects/:id/handovers` | PROJECT_MANAGER / ADMIN; `receiver_id` harus anggota aktif project dan bukan pengirimnya; divisi pengirim diambil dari data pengirim |
| PATCH | `/projects/:id/handovers/:handoverId/received` | Penerima yang dituju, tidak pernah pengirimnya. Kalau belum ada penerima: anggota aktif selain OBSERVER dan selain pengirimnya, yang lalu tercatat sebagai penerima |
| PATCH | `/projects/:id/handovers/:handoverId/returned` | PROJECT_MANAGER / ADMIN |

#### Attachment
| Method | Path | Catatan |
|---|---|---|
| POST | `/attachments` | multipart/form-data. ADMIN, PM, dan MEMBER project, atau pemilik request. OBSERVER dan akun VIEWER ditolak. Lampiran request hanya bisa diubah saat `DRAFT` atau `REVISION_REQUESTED` |
| GET | `/attachments?entity_type=X&entity_id=Y` | Ownership divalidasi di service; data yang sudah dihapus atau project terhapus dibalas 404 |
| GET | `/attachments/:id/download` | Mengirim berkasnya dengan nama asli, selalu sebagai unduhan |
| GET | `/attachments/:id/versions` | Riwayat versi file dengan nama sama, tanpa versi yang sudah dihapus |
| DELETE | `/attachments/:id` | Pengunggah (selama bukan OBSERVER atau akun VIEWER), PM project, atau ADMIN. Soft delete DB, lalu hapus dari S3 |

#### Notification
| Method | Path | Catatan |
|---|---|---|
| GET | `/notifications` | Query params: `page`, `limit`, `unread_only=true` |
| PATCH | `/notifications/:id/read` | |
| PATCH | `/notifications/read-all` | |
| GET | `/notifications/preferences` | |
| PUT | `/notifications/preferences` | Body: `{"type": "TASK_ASSIGNED", "enabled": false}` |

#### Dashboard, Search, Audit, Reporting
| Method | Path | Role |
|---|---|---|
| GET | `/dashboard` | Semua authenticated (data berbeda per role) |
| GET | `/search?q=<query>` | Semua authenticated (scope sesuai akses) |
| GET | `/audit-logs` | ADMIN |
| POST | `/reports/generate` | ADMIN (system-wide) |
| POST | `/projects/:id/reports/generate` | PROJECT_MANAGER / ADMIN (per project) |

#### Report Request Body
```json
{
  "type": "PROJECT",
  "format": "PDF"
}
```
`type` options: `PROJECT`, `MILESTONE`, `TASK`, `BUDGET`, `HANDOVER`
`format` options: `PDF`, `EXCEL`

#### Admin / Portfolio (ADMIN only)
| Method | Path | Deskripsi |
|---|---|---|
| POST | `/admin/projects` | Buat project langsung tanpa request workflow (auto-generate `project_code`, actor jadi PROJECT_MANAGER, budget opsional). Audit `CREATE_PROJECT_DIRECT`. |
| GET | `/admin/budget-years` | List pagu tahunan CAPEX/OPEX |
| POST | `/admin/budget-years` | Tambah pagu tahunan |
| PUT | `/admin/budget-years/:id` | Update pagu tahunan (optimistic locking) |
| DELETE | `/admin/budget-years/:id` | Hapus pagu tahunan |
| GET | `/admin/export` | Download JSON seluruh project + relasi (members, milestones, tasks, budget, transactions). Audit `EXPORT_DATA`. |
| POST | `/admin/import` | Upload JSON hasil export (multipart `file`). Tiap project dibuat ulang sebagai project baru dengan kode baru. Akun VIEWER masuk sebagai OBSERVER, dan ADMIN yang mengimpor menjadi PROJECT_MANAGER kalau tidak ada PM aktif. Audit `IMPORT_DATA`. |

#### Deadline / Portfolio (Semua authenticated, scope per role)
| Method | Path | Deskripsi |
|---|---|---|
| GET | `/projects/deadline?window=<overdue\|30\|60\|90>` | Project yang mendekati / melewati deadline; selain ADMIN hanya project yang diikuti |

**Import/Export Project**

File ini hanya berisi project. User, project request, lampiran, dan audit log tidak ikut, jadi bukan pengganti backup database (lihat 15.3).

`GET /admin/export` mengembalikan file `ppms-project-<timestamp>.json` berisi
`{ version, exported_at, exported_by, currency, projects: [...] }`. Setiap project menyertakan
seluruh members, milestones (dengan `ref_id`), tasks (dengan `milestone_ref_id`),
budget, dan transactions.

`POST /admin/import` menerima file JSON tersebut (maks. 20MB). Import bersifat
**non-destruktif**: tiap project dibuat sebagai project baru (`project_code` baru,
`created_by` = admin yang mengimpor). Milestone `ref_id` dipetakan ulang ke id baru
agar relasi task tetap konsisten. Member yang user-nya tidak ada akan dilewati, dan
selalu dipastikan ada minimal satu PROJECT_MANAGER aktif (fallback ke actor).
File dengan `currency` yang berbeda dari pengaturan aplikasi ditolak. File lama tanpa
`currency` dianggap berisi rupiah.
Response berisi ringkasan `{ total_projects, imported, skipped, errors, imported_project_ids }`.

---

## 9. Event Bus

PPMS menggunakan **in-memory event bus** untuk komunikasi antar-domain tanpa circular import. Event di-publish oleh service dan dikonsumsi oleh subscriber yang didaftarkan di `main.go`. `Publish` menjalankan subscriber di belakang layar; `PublishAndWait` menunggu sampai selesai, dipakai untuk hitung ulang health.

### 9.1 Event Catalog

| Event Name | Dipublish Oleh | Subscriber |
|---|---|---|
| `project.request.submitted` | RequestService | Notify semua ADMIN |
| `project.request.approved` | RequestService | Notify requester |
| `project.request.rejected` | RequestService | Notify requester |
| `project.request.revised` | RequestService | Notify semua ADMIN |
| `task.created` | TaskService | (logging) |
| `task.assigned` | TaskService | Notify user yang di-assign |
| `task.completed` | TaskService | Notify semua PM project |
| `task.progress_updated` | TaskService | Hitung ulang health project |
| `milestone.updated` | MilestoneService | Hitung ulang health project |
| `budget.warning` | TransactionService | Notify semua PM project (usage ≥ 80%) |
| `budget.over_limit` | TransactionService | Notify semua PM project (usage ≥ 100%) |
| `milestone.completed` | MilestoneService | Notify semua member project |
| `project.completed` | ProjectService | Notify semua member project |
| `handover.created` | HandoverService | Notify receiver + konfirmasi ke sender |
| `handover.sent` | HandoverService | Notify receiver (jika ada) |
| `handover.received` | HandoverService | Notify sender |

### 9.2 Menambahkan Event Baru

```go
// 1. Publish di service layer
s.eventBus.Publish(events.Event{
    Name: "entity.action_happened",
    Data: map[string]interface{}{
        "entity_id": 42,
        "user_id":   7,
    },
})

// 2. Subscribe di main.go (atau di events/notification_subscriber.go)
eventBus.Subscribe("entity.action_happened", func(e events.Event) {
    data := e.Data.(map[string]interface{})
    // lakukan sesuatu
})
```

> **Penting:** Subscriber berjalan di goroutine terpisah (lihat `bus.go`: `go handler(event)`). Pastikan handler aman untuk concurrent access dan tidak panic, karena panic di goroutine akan crash seluruh server.

---

## 10. File Storage (S3)

### 10.1 Bucket Structure

Satu bucket tertutup, dengan object path:
```
{ENTITY_TYPE}/{ENTITY_ID}/{UUID}
profile-photos/{USER_ID}/{UUID}.{jpg|png|webp}
branding/{logo|icon}/{UUID}.{jpg|png|webp}
```

Nama asli lampiran hanya disimpan di tabel `attachments`. Di development bucket dibuat otomatis saat unggahan pertama. Di production bucket harus dibuat sendiri (lihat 15.2).

### 10.2 Upload Flow

```
Frontend → POST /attachments (multipart/form-data)
         → AttachmentHandler
         → AttachmentService:
             1. Validasi entity_type
             2. Validasi hak ubah (role project / pemilik request yang masih draft atau diminta revisi)
             3. Validasi ukuran file (max 25MB)
             4. Deteksi MIME via magic bytes (512 byte pertama)
             5. Upload ke S3
             6. Simpan metadata ke tabel attachments (status request dicek lagi)
         → Response: attachment record
```

### 10.3 Download Flow

```
Frontend → GET /attachments/:id/download
         → AttachmentService:
             1. Validasi ownership
             2. Buka berkas dari S3
         → Response: isi berkas (Content-Disposition: attachment)
```

Berkas dikirim lewat backend supaya hak akses diperiksa di setiap unduhan dan bucket tidak perlu bisa diakses browser. Berkas yang hilang dari S3 dibalas 404.

### 10.4 Supported File Types

| MIME Type | Extension |
|---|---|
| `application/pdf` | .pdf |
| `image/jpeg` | .jpg, .jpeg |
| `image/png` | .png |
| `image/webp` | .webp |
| `application/msword` | .doc (tanda awal berkas dan ekstensinya harus cocok) |
| `application/vnd.openxmlformats-officedocument.wordprocessingml.document` | .docx |
| `application/vnd.ms-excel` | .xls (sama seperti .doc) |
| `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet` | .xlsx |
| `text/csv` | .csv |
| `text/plain` | .txt |
| `application/zip` | .zip (juga menangkap .docx/.xlsx yang tidak terdeteksi spesifik) |

---

## 11. Notification System

### 11.1 Notification Types

| Type | Trigger |
|---|---|
| `REQUEST_SUBMITTED` | Project request disubmit |
| `REQUEST_APPROVED` | Project request diapprove |
| `REQUEST_REJECTED` | Project request ditolak permanen |
| `REVISION_REQUESTED` | Admin meminta revisi project request |
| `REQUEST_REVISED` | Project request direvisi oleh requester |
| `TASK_ASSIGNED` | User di-assign ke task |
| `TASK_COMPLETED` | Task ditandai selesai |
| `TASK_OVERDUE` | Task melewati due date dan belum DONE/CANCELLED |
| `TASK_DUE_SOON` | Task jatuh tempo hari ini atau besok dan belum DONE/CANCELLED |
| `MILESTONE_COMPLETED` | Milestone ditandai selesai |
| `PROJECT_COMPLETED` | Project ditandai selesai |
| `BUDGET_WARNING` | Budget usage ≥ 80% |
| `BUDGET_OVER_LIMIT` | Budget usage ≥ 100% |
| `HANDOVER_CREATED` | Handover dibuat (notify receiver + konfirmasi ke sender) |
| `HANDOVER_SENT` | Handover dibuat (notify receiver) |
| `HANDOVER_RECEIVED` | Handover ditandai diterima (notify sender) |

`TASK_OVERDUE` dan `TASK_DUE_SOON` dikirim oleh scheduler per jam (`cmd/api/task_reminder.go`), paling banyak sekali sehari per task untuk setiap assignee.

Judul dan pesan disusun dalam bahasa penerima dari `internal/domain/notification/service/texts.go`, begitu juga emailnya. Pemanggil cukup mengirim `Type` dan `Args`. Jenis baru wajib ditambahkan ke kamus itu dalam kedua bahasa. Notifikasi yang sudah tersimpan tidak ikut berubah saat bahasa diganti.

Tautan di email diawali `FRONTEND_URL`, jadi isi dengan alamat situs yang sebenarnya di production.

### 11.2 Opt-Out (Mute per Type)

User bisa mute tipe notifikasi tertentu via `PUT /notifications/preferences`. Default **semua notifikasi aktif** (opt-out model). Jika preference diset `enabled: false`, notifikasi tidak dibuat sama sekali (bukan dibuat tapi disembunyikan).

### 11.3 Polling vs WebSocket

Frontend saat ini menggunakan **polling setiap 30 detik** (`refetchInterval: 30000` di TanStack Query). WebSocket akan diimplementasikan di roadmap v2.0 sesuai SDD section 20.

---

## 12. Reporting

### 12.1 Report Types & Scopes

| Type | System-wide (ADMIN) | Per-Project (PM / ADMIN) |
|---|---|---|
| PROJECT | ✅ | ✅ |
| MILESTONE | ✅ | ✅ |
| TASK | ✅ | ✅ |
| BUDGET | ✅ | ✅ |
| HANDOVER | ✅ | ✅ |

### 12.2 Export Formats

- **PDF** — menggunakan `gofpdf` dengan font DejaVu. Teks panjang turun baris, dan header kolom diulang di tiap halaman. Emoji serta huruf Cina, Jepang, dan Korea belum didukung
- **Excel (.xlsx)** — menggunakan `excelize v2`, satu sheet per report type

Laporan memakai bahasa pengunduhnya, termasuk label status dan prioritas. Teksnya ada di `internal/domain/reporting/service/texts.go`, dan susunan tabelnya (`table.go`) dipakai bersama oleh PDF dan Excel.

Laporan selalu dibaca dari data terbaru. Laporan `BUDGET` menulis kode mata uang di judul kolomnya. Tanggal ditulis `YYYY-MM-DD` di semua format, dan jam memakai zona waktu perusahaan.

### 12.3 Generate Report

```bash
# System-wide (ADMIN only)
curl -X POST https://api.ppms.yourcompany.com/api/v1/reports/generate \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"type":"BUDGET","format":"EXCEL"}' \
  --output budget_report.xlsx

# Per-project (PROJECT_MANAGER atau ADMIN)
curl -X POST https://api.ppms.yourcompany.com/api/v1/projects/5/reports/generate \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"type":"TASK","format":"PDF"}' \
  --output task_report.pdf
```

---

## 13. Audit Logging

### 13.1 Yang Dicatat

| Module | Action(s) yang Di-log |
|---|---|
| `auth` | LOGIN_SUCCESS, LOGIN_FAILED, PASSWORD_CHANGED, SESSIONS_REVOKED |
| `user` | CREATE_USER, UPDATE_USER, ASSIGN_ROLE, DEACTIVATE_USER, RESTORE_USER |
| `division` | CREATE_DIVISION, UPDATE_DIVISION, DELETE_DIVISION |
| `branding` | UPDATE_BRANDING, UPDATE_BRANDING_LOGO, UPDATE_BRANDING_ICON |
| `project_request` | SUBMIT_REQUEST, REVIEW_REQUEST_APPROVED/REJECTED/REQUEST_REVISION, REVISE_REQUEST |
| `project` | CHANGE_PROJECT_STATUS, CREATE_PROJECT_DIRECT |
| `import_export` | EXPORT_DATA, IMPORT_DATA |
| `budget` (portfolio) | CREATE_BUDGET_YEAR, UPDATE_BUDGET_YEAR, DELETE_BUDGET_YEAR |
| `milestone` | CREATE_MILESTONE, UPDATE_MILESTONE, CHANGE_MILESTONE_STATUS, REORDER_MILESTONES, DELETE_MILESTONE |
| `task` | CREATE_TASK, UPDATE_TASK, CHANGE_TASK_STATUS, UPDATE_TASK_PROGRESS, ASSIGN_TASK_USERS, DELETE_TASK |
| `budget` | CREATE_BUDGET, UPDATE_BUDGET_ALLOCATION, CREATE_TRANSACTION_EXPENSE/REFUND/ADJUSTMENT |
| `attachment` | UPLOAD_FILE, DOWNLOAD_FILE, DELETE_FILE |
| `handover` | CREATE_HANDOVER, MARK_HANDOVER_RECEIVED, MARK_HANDOVER_RETURNED |

### 13.2 Redacted Fields

Field berikut **selalu** di-`[REDACTED]` sebelum disimpan ke `old_data`/`new_data`:
- `password_hash`
- `password`
- `refresh_token_hash`
- `access_token`
- `refresh_token`
- `old_password`
- `new_password`

### 13.3 Immutability

Tabel `audit_logs` tidak memiliki endpoint UPDATE atau DELETE. Bersifat append-only by design. Hanya ADMIN yang bisa membaca via `GET /audit-logs`.

---

## 14. Frontend Architecture

### 14.1 State Management

PPMS tidak menggunakan Redux/Zustand untuk server state. Semua state yang berasal dari API dikelola oleh **TanStack Query** (caching, refetching, optimistic updates). State UI lokal yang kecil (form input, toggle) menggunakan `useState`.

### 14.2 Auth Flow (Frontend)

Access token dan refresh token disimpan di cookie httpOnly, jadi tidak bisa dibaca JavaScript. Frontend tidak menyimpan token maupun data user di `localStorage` atau `sessionStorage`.

```
Aplikasi dibuka / login berhasil → AuthContext memuat profil dari GET /me

Request ke API → cookie terkirim otomatis
              → Jika 401 → axiosInstance memanggil POST /auth/refresh
                           (satu refresh dipakai bersama semua request)
              → Refresh berhasil → ulangi request awal
              → Refresh 401 → sesi berakhir → /login, lalu kembali ke halaman semula
              → Refresh gagal karena gangguan → pesan error, pengguna tetap di halamannya
```

Kalau `GET /me` gagal karena gangguan saat aplikasi dibuka, halaman menampilkan pesan dengan tombol "Coba lagi". Cache TanStack Query, kecuali identitas aplikasi, dikosongkan setiap login supaya data akun sebelumnya tidak terlihat.

### 14.3 Route Guard

```typescript
// Semua route di dalam DashboardLayout dibungkus ProtectedRoute
<Route element={<ProtectedRoute />}>
  <Route element={<DashboardLayout />}>
    ...
    // Route dengan role restriction:
    <Route element={<ProtectedRoute allowedRoles={["ADMIN"]} />}>
      <Route path="/audit-logs" element={<AuditLogPage />} />
    </Route>
  </Route>
</Route>
```

### 14.4 Pengaturan Aplikasi

ADMIN mengatur nama, logo, ikon, dan warna di Settings → Pengaturan Aplikasi (`/settings/branding`). Hasilnya dipakai di halaman login, sidebar, tab browser, serta email kode login dan notifikasi. Email kegagalan backup tetap memakai nama PPMS, karena bisa terkirim saat database mati. Tanpa ikon, aplikasi menampilkan huruf pertama namanya.

`useApplyBranding` memasang warna pilihan sebagai variabel CSS `--brand`, lalu `src/index.css` menghitung warna turunannya. Komponen baru cukup memakai kelas `primary-*`. Di CSS atau grafik, tulis `var(--color-primary-600)`. Warna selain bawaan butuh browser yang mendukung relative color syntax (Chrome dan Edge 119, Safari 16.4, Firefox 128, atau lebih baru).

Identitas terakhir disimpan di `localStorage` (`ppms-branding`) supaya nama dan warna bawaan tidak sempat terlihat saat halaman dimuat.

Uang, tanggal, dan jam ditampilkan lewat `useFormat()` (`features/branding/hooks/useFormat.ts`). Jangan memakai `toLocaleString` langsung, karena hasilnya mengikuti browser. Pilih fungsi menurut jenis datanya:

| Fungsi | Untuk |
|---|---|
| `money` | Jumlah uang; `moneyStep` untuk `step` di input |
| `date` | Tanggal tanpa jam, misalnya `due_date` |
| `dateTime`, `dateTimeWithSeconds` | Waktu, misalnya `created_at`, menurut zona perusahaan |
| `dayOf` | Tanggal dari sebuah waktu, menurut zona perusahaan |

Input tanggal bawaan browser tetap memakai format browser.

### 14.5 Bahasa

Aplikasi tersedia dalam bahasa Indonesia dan Inggris. Bahasa yang dipakai adalah pilihan user, atau bahasa perusahaan kalau user belum memilih. Bahasa terpisah dari format angka dan tanggal. Pilihannya belum ada di tampilan, jadi sementara diatur lewat `PUT /me/language` dan `PUT /admin/branding`.

Teks ditulis di `src/i18n/id.ts` dan `src/i18n/en.ts`, lalu dipakai lewat `useTexts()`. Di luar komponen React, pakai `currentTexts()`. Build gagal kalau ada teks yang belum diterjemahkan. Menu, komponen bersama, dan pesan error sudah memakai kamus ini; isi tiap halaman belum.

### 14.6 Error Handling (Frontend)

Semua error dari API memiliki struktur `{ success: false, code: string, message: string }`. Frontend memetakan `code` ke kalimat dalam bahasa pengguna menggunakan `src/lib/errorMessages.ts`. `message` berbahasa Inggris untuk pengembang dan tidak ditampilkan, jadi kode baru perlu ditambahkan ke kamus.

---

## 15. Deployment

### 15.1 Development

```bash
docker compose up -d --build
```

Backend di container menjalankan binary yang dibuat saat build image, bukan source code lokal. Setiap kali kode backend berubah, build ulang dengan `docker compose up -d --build backend`.

Akses services:
- Frontend (Vite dev server): http://localhost:5174
- Backend: http://localhost:8081
- Konsol S3 tiruan: http://localhost:9003

### 15.2 Production

```bash
# 1. Siapkan .env dengan nilai production yang sesungguhnya, dan .env.backup (lihat 15.3)
# 2. Build & run dengan override file production
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build

# 3. Jalankan migration (binary ./migrate otomatis membaca DB config dari .env)
docker compose exec backend ./migrate -direction up
```

Perbedaan utama `docker-compose.prod.yml`:
- `APP_ENV` diisi `production`, sehingga backend menolak start kalau secret di `.env` masih lemah (lihat 5.2)
- Hanya port frontend yang terbuka ke jaringan. PostgreSQL tidak membuka port, dan backend hanya bisa diakses dari server itu sendiri (`127.0.0.1:8080`). Butuh Docker Compose 2.24.4 ke atas, karena memakai `!reset` dan `!override`
- S3 tiruan tidak dijalankan. Compose menolak start kalau `S3_*` belum diisi di `.env`
- Frontend di-build static + served via nginx (bukan Vite dev server)
- Service `backup` menyalin database secara terjadwal (lihat 15.3)

Batas CPU/memori belum aktif.

**S3.** Sebelum menjalankan production:
1. Buat bucket dengan semua akses publik diblokir, lalu aktifkan versioning supaya berkas yang terhapus karena salah masih bisa dipulihkan.
2. Buat kunci khusus aplikasi dengan izin `s3:GetObject`, `s3:PutObject`, dan `s3:DeleteObject` di isi bucket, serta `s3:ListBucket` di bucket itu. Tanpa `s3:ListBucket`, AWS membalas 403 untuk berkas yang tidak ada, dan pengguna melihat error server alih-alih "tidak ditemukan".
3. Isi `S3_*` di `.env`.

Berkas di volume `minio_data` dari instalasi lama tidak dipindahkan otomatis. Salin dulu ke bucket baru dengan nama objek yang sama.

**HTTPS.** Di production, cookie login hanya dikirim lewat HTTPS, jadi perlu proxy TLS di depan container frontend. Tanpa pengaturan tambahan, nginx melihat semua pengguna sebagai satu IP, yaitu IP proxy itu, sehingga batas percobaan per IP berlaku untuk semua orang bersama-sama. Tambahkan alamat proxy TLS ke blok `server` di `frontend/nginx.conf`:

```nginx
set_real_ip_from 10.0.0.5;          # ganti dengan alamat proxy TLS yang terlihat oleh nginx
real_ip_header X-Forwarded-For;
real_ip_recursive on;
```

Isi alamatnya sesempit mungkin. Siapa pun yang memakai alamat di rentang itu bisa memalsukan IP-nya.

### 15.3 Backup & Recovery

Service `backup` di `docker-compose.prod.yml` menyalin database ke bucket S3 khusus setiap 6 jam. Setiap salinan dibaca sampai akhir sebelum diunggah, jadi berkas yang rusak tidak tersimpan sebagai backup.

Yang **tidak** ikut backup ini:
- Lampiran. Berkasnya ada di bucket lampiran dan dijaga oleh versioning di bucket itu.
- `.env` dan `.env.backup`. Simpan salinannya di pengelola password.

**Persiapan**, sekali sebelum production dijalankan:
1. Buat bucket kedua khusus backup. Blokir semua akses publik dan aktifkan versioning.
2. Buat kunci terpisah dari kunci aplikasi, dengan izin `s3:PutObject` dan `s3:GetObject` di isi bucket, serta `s3:ListBucket` di bucket itu. Jangan beri izin menghapus, supaya backup tetap ada kalau kuncinya bocor.
3. Pasang aturan lifecycle di bucket: objek kedaluwarsa setelah 30 hari, dan versi lama (noncurrent) dihapus permanen beberapa hari sesudahnya. Aplikasi tidak menghapus backup lama.
4. Buat `.env.backup` di sebelah `.env`. Compose production menolak berjalan tanpa berkas ini.

```env
S3_ENDPOINT=s3.ap-southeast-3.amazonaws.com
S3_REGION=ap-southeast-3
S3_ACCESS_KEY=                 # kunci khusus backup
S3_SECRET_KEY=
BACKUP_S3_BUCKET=ppms-backup   # tidak boleh sama dengan S3_BUCKET di .env
BACKUP_ALERT_EMAIL=it@perusahaan.com   # satu alamat; pakai alamat grup untuk beberapa orang
```

**Kalau backup gagal**, percobaan diulang setiap 15 menit dan email dikirim ke `BACKUP_ALERT_EMAIL`, paling banyak sekali sehari selama masalahnya belum selesai. Email memakai `SMTP_*` di `.env` (lihat 5.2). Container juga ditandai `unhealthy` di `docker compose ps` kalau sudah 12 jam tanpa backup. Kalau seluruh server mati, tidak ada email yang terkirim, jadi server tetap perlu dipantau dari luar.

Perintah di bawah memakai singkatan ini:

```bash
alias dcp='docker compose -f docker-compose.yml -f docker-compose.prod.yml'

dcp logs backup                     # hasil backup terakhir
dcp exec backup ./backup sekarang   # backup saat ini juga, mis. sebelum migration
dcp exec backup ./backup daftar     # semua backup, terbaru di atas

# Uji email: backup database yang tidak ada pasti gagal. Hentikan dengan Ctrl+C setelah email masuk
dcp run --rm -e DB_NAME=uji_email backup
```

**Memulihkan.** Backup selalu dipulihkan ke database baru. Database lama tidak disentuh, jadi Anda bisa kembali kalau salah memilih.

```bash
dcp stop backend                                                     # supaya tidak ada data baru di database lama
dcp exec backup ./backup daftar                                      # pilih berkasnya
dcp exec backup ./backup pulihkan ppms_db-20270101-060000.dump ppms_pulih
# ubah DB_NAME=ppms_pulih di .env, lalu:
dcp up -d
dcp exec backend ./migrate -direction up                             # kalau backup lebih lama dari versi aplikasi
```

- Data yang masuk setelah backup dibuat tidak ikut dipulihkan.
- Di server baru, service `backup` langsung menyalin database yang masih kosong. Pilih berkas dari tanggal dan ukurannya, jangan otomatis yang paling atas.
- Lakukan latihan pemulihan ke database percobaan secara berkala, lalu hapus database itu.

### 15.4 Health Monitoring

| Endpoint | Deskripsi |
|---|---|
| `GET /health` | Selalu 200 jika process jalan |
| `GET /ready` | 200 jika database reachable, 503 jika tidak |

---

## 16. Testing

### 16.1 Manual E2E Testing

Ikuti checklist di `ppms-backend/docs/testing/e2e-checklist.md`. Checklist dipetakan langsung ke acceptance criteria SRS section 6:
1. Functional requirements per modul
2. State machine compliance
3. Permission engine (permission matrix)
4. Audit trail completeness
5. NFR performance & security

### 16.2 Load Testing

```bash
# Install k6
brew install k6  # macOS
sudo apt-get install k6  # Debian/Ubuntu

# Jalankan test
k6 run ppms-backend/loadtest/scenario.js

# Dengan custom environment
k6 run \
  -e BASE_URL=http://localhost:8081/api/v1 \
  -e TEST_EMAIL=john@ppms.local \
  -e TEST_PASSWORD=Password123 \
  ppms-backend/loadtest/scenario.js
```

**Threshold yang harus lolos (NFR-01):**
- `http_req_duration` p95 < 3000ms
- `http_req_duration{endpoint:dashboard}` p95 < 5000ms
- `http_req_failed` < 1%

### 16.3 Soft Delete Testing

Ikuti checklist di `ppms-backend/docs/testing/soft-delete-checklist.md` sebelum go-live.

### 16.4 Tes Otomatis Backend

Dijalankan dari folder `backend/`:

```bash
docker compose up -d postgres   # dari root project
go vet ./...
go test ./...
```

Tes API di `backend/cmd/api/` memanggil router yang sama dengan server sungguhan. Setiap run, tes membuat ulang database `ppms_test`, menjalankan migrasi up, down, lalu up lagi, dan mengisi data uji sendiri, jadi database development tidak tersentuh. Kalau Postgres tidak bisa dihubungi, tes API gagal dengan pesan yang menjelaskan penyebabnya.

| Env | Fungsi |
|---|---|
| `TES_DB_HOST`, `TES_DB_PORT` | Alamat Postgres untuk tes. Bawaan `127.0.0.1` dan `POSTGRES_HOST_PORT` (5433) |
| `TES_DB_USER`, `TES_DB_PASSWORD` | Bawaan dari `DB_USER`/`DB_PASSWORD` di `.env` |
| `TES_API_LEWATI=1` | Melewati semua tes API, mis. di mesin tanpa Postgres |
| `TES_BUG=1` | Ikut menjalankan tes bug yang sudah diketahui tapi belum diperbaiki |

Kalau Docker berjalan di WSL dan port 5433 tidak bisa diakses dari Windows, isi `TES_DB_HOST` dengan IP dari `wsl hostname -I`, dan biarkan satu terminal WSL tetap terbuka. Tanpa itu, VM WSL bisa berhenti sendiri dan Postgres ikut mati.

Isi tes API:

- Peta hak akses (`akses_test.go`). Setiap route selain daftar `routePublik` harus menolak request tanpa login. Peran yang lolos tiap route dicatat di `testdata/akses.golden`. Kalau hak akses memang sengaja diubah, perbarui file itu dengan `go test ./cmd/api -run TestFotoHakAkses -update` lalu commit, supaya perubahannya terlihat di diff PR.
- Backup (`cmd/backup/`). Butuh `pg_dump` di komputer itu. Tes pemulihan di-skip kalau versi utama `pg_restore` berbeda dari server; untuk menjalankannya, pakai perintah Docker di bawah.
- Bug diketahui (`idor_test.go`). Tes untuk bug yang belum diperbaiki memanggil `bugDiketahui(...)` dan di-skip dengan pesan `BUG DIKETAHUI`. Setelah bug diperbaiki, jalankan dengan `TES_BUG=1` sampai lulus, lalu hapus panggilan itu.

Tes backup dengan alat PostgreSQL 16, dijalankan dari root project saat container `ppms-postgres` hidup:

```bash
docker run --rm --network container:ppms-postgres -v "$PWD:/app" -w /app/backend -e TES_DB_PORT=5432 \
  golang:1.27.5-alpine3.24 sh -c "apk add -q postgresql16-client && go test -v ./cmd/backup"
```

Pemeriksaan celah keamanan di library, sebaiknya diulang sebelum rilis:

```bash
cd backend && go run golang.org/x/vuln/cmd/govulncheck@latest ./...
cd frontend && npm audit
```

---

## 17. Known Limitations & Roadmap

### 17.1 Known Limitations (MVP v1.0)

| Item | Status | Catatan |
|---|---|---|
| Notification polling (30s interval) | MVP — bukan real-time | WebSocket di roadmap v2.0 |
| Rate limiter in-memory (single instance only) | MVP | Ganti Redis-based jika scale ke multi-instance |
| Restore endpoint hanya untuk User | MVP | Division, Milestone, Task, Attachment belum punya restore endpoint |
| No automated test suite | MVP | E2E checklist manual; automated test menjadi inisiatif terpisah pasca-MVP |
| Reporting MILESTONE & HANDOVER belum ditest di production | MVP | SQL query sudah ada, belum ada test data representative |

### 17.2 Roadmap

**v1.5 (Near-term)**
- Email notification (channel sudah disiapkan di tabel `notifications.channel`)
- Scheduled reporting (PDF/Excel dikirim otomatis via email per periode)
- Restore endpoints untuk semua entity (Division, Milestone, Task, Attachment)
- Redis-based rate limiter (untuk multi-instance deployment)

**v2.0 (Medium-term)**
- WebSocket notification (menggantikan polling 30 detik)
- KPI Analytics dashboard (trend analysis, burndown chart)
- Automated test suite (Go `httptest` untuk integration tests)
- httpOnly cookie untuk token storage

**v3.0 (Long-term)**
- Historical Project Snapshots
- Multi-Level Approval Workflow
- External Client Portal
- Mobile Application
- Integration dengan ERP eksternal
- AI Recommendation System

---

## Appendix: Useful Commands

```bash
# Masuk ke container database
docker exec -it ppms-postgres psql -U ppms_user -d ppms_db

# Jalankan semua migration yang pending
docker compose exec backend ./migrate -direction up

# Rollback 1 migration terakhir
docker compose exec backend ./migrate -direction down -steps 1

# Lihat versi migration terakhir (via standalone CLI)
migrate -path ppms-backend/migrations \
  -database "postgres://ppms_user:change_me@localhost:5432/ppms_db?sslmode=disable" version

# Buat migration baru
migrate create -ext sql -dir migrations -seq <nama_migration>

# Tidy Go modules
cd ppms-backend && go mod tidy

# Build backend binary secara lokal
cd ppms-backend && go build -o ppms-api ./cmd/api

# Rebuild hanya backend container
docker compose up -d --build backend

# Lihat log backend secara realtime
docker logs -f ppms-backend

# Lihat log backup (production)
docker compose -f docker-compose.yml -f docker-compose.prod.yml logs backup

# Reset semua (hati-hati: menghapus semua data)
docker compose down -v
```

---
