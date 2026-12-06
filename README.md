# Role Management Service (`role-service`)

Backend REST API berbasis **Go + Gin + GORM + PostgreSQL** untuk mengelola definisi peran pengguna (**Role-Based Access Control / RBAC**), normalisasi kode slug, proteksi _system roles_, serta menjadi sumber kebenaran (_source of truth_) validasi lintas-service bagi `menu-service` dan `auth-service`.

---

## ✨ Fitur Utama

- **Automatic Slug Normalization:** Input `code` otomatis dinormalisasi menjadi huruf kecil dengan pemisah underscore (contoh: `"Staff Gudang"` → `"staff_gudang"`).
- **System Role Protection:** Role bawaan sistem dengan flag `is_system: true` (`admin`, `pengajar`, `user`) dilindungi agar tidak dapat dihapus dan kode uniknya (`code`) tidak dapat diubah.
- **Default Role Seeder:** Otomatis mengisi 3 role bawaan (`admin`, `pengajar`, `user`) ke dalam database saat pertama kali server dijalankan melalui `SeedDefaultRoles()`.
- **Cross-Service Lookup Endpoint:** Menyediakan endpoint `GET /api/v1/roles/code/:code` yang dipanggil secara langsung oleh `menu-service` (`:8080`) dan `auth-service` (`:8082`) untuk memvalidasi keberadaan dan keaktifan role sebelum penyimpanan data.
- **CORS & GORM AutoMigrate:** Mendukung akses lintas origin dari aplikasi frontend (React / Next.js MFE) serta pembuatan skema tabel, unique index, dan UUID v4 (`BeforeCreate`) secara otomatis.

---

## 🛠️ Tech Stack

- **Language:** Go (`v1.24+`)
- **Web Framework:** Gin (`github.com/gin-gonic/gin`)
- **ORM:** GORM (`gorm.io/gorm`, `gorm.io/driver/postgres`)
- **Database:** PostgreSQL (`db_role` pada Shared Docker Container `shared-postgres-db`)
- **Utilities:** Google UUID (`github.com/google/uuid`), Godotenv (`github.com/joho/godotenv`)

---

## 📁 Struktur Project

```text
role-service/
├── cmd/
│   └── api/
│       └── main.go                 # Entry point, CORS, AutoMigrate, Seeder, & registrasi routing Gin
├── internal/
│   ├── config/
│   │   └── database.go             # Konfigurasi koneksi PostgreSQL (db_role) via GORM
│   ├── model/
│   │   └── role.go                 # Struct model Role, tag GORM, dan hook BeforeCreate UUID
│   ├── repository/
│   │   └── role_repository.go      # Query database, lookup by ID/Code, & pengecekan duplikasi
│   ├── service/
│   │   └── role_service.go         # Normalisasi slug code, proteksi is_system, & seeder
│   └── handler/
│       └── role_handler.go         # HTTP request binding & response formatting
├── .env                            # Konfigurasi environment lokal
└── go.mod                          # Definisi module & dependencies Go
```

---

## 🗄️ Desain Database & ERD

Menggunakan database terisolasi **`db_role`** di dalam instance `shared-postgres-db` dengan kolom `code` sebagai _logical foreign key_ yang direferensikan oleh `menu-service` (`menus.role_id`) dan `auth-service` (`users.role_code`).

### Entity-Relationship Diagram (ERD)

```text
+-----------------------------------+
|               roles               |
+-----------------------------------+
| PK | id (VARCHAR 36 / UUID)       |
| UQ | code (VARCHAR 50)            |<---- (Referenced by menu-service & auth-service)
|    | name (VARCHAR 100)           |
|    | description (TEXT, NULL)     |
|    | is_system (BOOLEAN)          |
|    | is_active (BOOLEAN)          |
|    | created_at (TIMESTAMP)       |
|    | updated_at (TIMESTAMP)       |
+-----------------------------------+
```

### Skema Tabel (`AutoMigrate` Output)

```sql
CREATE TABLE roles (
    id VARCHAR(36) PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT NULL,
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
```

---

## ⚙️ Instalasi & Menjalankan Project

### 1. Konfigurasi `.env`

Buat file `.env` di root direktori `role-service`:

```env
APP_PORT=8081
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=postgres
DB_PASS=password_anda
DB_NAME=db_role
DB_SSLMODE=disable
```

### 2. Pastikan Shared PostgreSQL Aktif

```bash
cd ../shared-db && docker compose up -d
```

### 3. Install Dependencies & Jalankan Server

```bash
cd role-service
go mod tidy
go run cmd/api/main.go
```

Server akan berjalan pada `http://localhost:8081`, otomatis menjalankan `db.AutoMigrate(&model.Role{})`, serta mengisi 3 role bawaan (`admin`, `pengajar`, `user`).

---

## 📡 Dokumentasi REST API

Base URL: `http://localhost:8081/api/v1`

### 1. Health Check

- **Endpoint:** `GET /ping` _(di luar grup `/api/v1`)_
- **Response (`200 OK`):**
  ```json
  {
    "status": "success",
    "message": "Role Service aktif & Database terhubung!"
  }
  ```

### 2. Ambil Semua Daftar Role

- **Endpoint:** `GET /api/v1/roles?active_only=true`
- **Query Parameters:**
  - `active_only` _(opsional)_: Isi `true` untuk menyaring hanya role dengan `is_active: true`.
- **Response (`200 OK`):**
  ```json
  {
    "status": "success",
    "data": [
      {
        "id": "11111111-1111-1111-1111-111111111111",
        "code": "admin",
        "name": "Administrator",
        "description": "Akses penuh ke seluruh fitur sistem",
        "is_system": true,
        "is_active": true,
        "created_at": "2026-12-06T10:00:00+07:00",
        "updated_at": "2026-12-06T10:00:00+07:00"
      },
      {
        "id": "22222222-2222-2222-2222-222222222222",
        "code": "pengajar",
        "name": "Pengajar",
        "description": "Mengelola materi dan aktivitas pembelajaran",
        "is_system": true,
        "is_active": true,
        "created_at": "2026-12-06T10:00:00+07:00",
        "updated_at": "2026-12-06T10:00:00+07:00"
      }
    ]
  }
  ```

### 3. Ambil Detail Role Berdasarkan Code (Validasi Lintas Service)

- **Endpoint:** `GET /api/v1/roles/code/:code`
- **Contoh:** `GET /api/v1/roles/code/pengajar`
- **Response (`200 OK`):**
  ```json
  {
    "status": "success",
    "data": {
      "id": "22222222-2222-2222-2222-222222222222",
      "code": "pengajar",
      "name": "Pengajar",
      "description": "Mengelola materi dan aktivitas pembelajaran",
      "is_system": true,
      "is_active": true,
      "created_at": "2026-12-06T10:00:00+07:00",
      "updated_at": "2026-12-06T10:00:00+07:00"
    }
  }
  ```

### 4. Ambil Detail Role Berdasarkan ID

- **Endpoint:** `GET /api/v1/roles/:id`
- **Response (`200 OK`):** Mengembalikan objek detail role berdasarkan UUID `id`.

### 5. Tambah Role Kustom Baru

- **Endpoint:** `POST /api/v1/roles`
- **Request Body:**
  ```json
  {
    "code": "Staff Gudang",
    "name": "Staff Operasional Gudang",
    "description": "Mengelola stok barang masuk dan keluar"
  }
  ```
- **Response (`201 Created`):** Mengembalikan objek role baru dengan `"code": "staff_gudang"` dan `"is_system": false`.

### 6. Perbarui Data Role

- **Endpoint:** `PUT /api/v1/roles/:id`
- **Request Body:**
  ```json
  {
    "name": "Staff Gudang Utama",
    "description": "Mengelola seluruh gudang cabang",
    "is_active": true
  }
  ```
- **Response (`200 OK`):** Mengembalikan objek role yang telah diperbarui.

### 7. Hapus Role

- **Endpoint:** `DELETE /api/v1/roles/:id`
- **Response (`200 OK`):**
  ```json
  {
    "status": "success",
    "message": "Role berhasil dihapus"
  }
  ```
- **Catatan:** Mengembalikan `400 Bad Request` apabila `is_system` bernilai `true` (`admin`, `pengajar`, `user`).

---

## 🔗 Strategi Integrasi Lintas Service

- **Dengan `menu-service` (`:8080`):** Setiap penambahan menu baru (`POST /api/v1/menus`) memanggil `GET /api/v1/roles/code/:code` untuk memastikan `role_id` terdaftar dan memiliki `is_active: true`.
- **Dengan `auth-service` (`:8082`):** Setiap registrasi user baru, pembuatan user oleh admin, maupun perubahan role (`PATCH /api/v1/users/:id/role`) memvalidasi `role_code` ke endpoint `GET /api/v1/roles/code/:code`.
- **Dengan Frontend (`React / Next.js MFE`):** Frontend mengambil daftar role dari `GET /api/v1/roles` untuk merender tab pada **Menu Management** serta opsi dropdown pilihan role pada **User Management**.
