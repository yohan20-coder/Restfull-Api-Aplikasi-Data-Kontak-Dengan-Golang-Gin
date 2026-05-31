# Go RESTful API — Gin + MySQL

Aplikasi RESTful API menggunakan **Go**, framework **Gin**, dan database **MySQL**.  
Mengimplementasikan API spec dari [ProgrammerZamanNow](https://github.com/ProgrammerZamanNow/belajar-nodejs-restful-api).

---

## Daftar Isi
1. [Struktur Proyek](#struktur-proyek)
2. [Teknologi yang Digunakan](#teknologi)
3. [Cara Menjalankan](#cara-menjalankan)
4. [API Endpoints](#api-endpoints)
5. [Arsitektur & Penjelasan Kode](#arsitektur)
6. [Contoh Request (curl)](#contoh-request)

---

## Struktur Proyek

```
go-restful-api/
├── cmd/
│   └── main.go                    # Entry point, dependency injection & router
├── config/
│   └── database.go                # Konfigurasi koneksi MySQL
├── database/
│   └── migration.sql              # DDL untuk membuat tabel
├── internal/
│   ├── model/
│   │   ├── user.go                # Struct User, request & response
│   │   ├── contact.go             # Struct Contact, request & response
│   │   └── address.go             # Struct Address, request & response
│   ├── repository/
│   │   ├── user_repository.go     # Query SQL untuk tabel users
│   │   ├── contact_repository.go  # Query SQL untuk tabel contacts
│   │   └── address_repository.go  # Query SQL untuk tabel addresses
│   ├── service/
│   │   ├── user_service.go        # Business logic user
│   │   ├── contact_service.go     # Business logic contact
│   │   └── address_service.go     # Business logic address
│   ├── handler/
│   │   ├── user_handler.go        # HTTP handler user
│   │   ├── contact_handler.go     # HTTP handler contact
│   │   └── address_handler.go     # HTTP handler address
│   └── middleware/
│       └── auth.go                # Middleware autentikasi token
└── go.mod
```

---

## Teknologi

| Teknologi | Versi | Fungsi |
|-----------|-------|--------|
| Go | 1.22+ | Bahasa pemrograman |
| Gin | v1.10 | HTTP framework |
| MySQL | 8.x | Database |
| go-sql-driver/mysql | v1.8 | Driver MySQL |
| bcrypt | — | Hash password |
| google/uuid | v1.6 | Generate token |

---

## Cara Menjalankan

### 1. Persiapan Database

Jalankan script SQL untuk membuat database dan tabel:

```bash
mysql -u root -p < database/migration.sql
```

### 2. Konfigurasi Environment Variable

```bash
export DB_HOST=localhost
export DB_PORT=3306
export DB_USER=root
export DB_PASSWORD=your_password
export DB_NAME=go_restful_api
```

### 3. Install Dependency & Jalankan

```bash
go mod tidy
go run cmd/main.go
```

Server akan berjalan di `http://localhost:8080`.

---

## API Endpoints

### User

| Method | Endpoint | Auth | Keterangan |
|--------|----------|------|------------|
| POST | `/api/users` | ❌ | Registrasi user baru |
| POST | `/api/users/login` | ❌ | Login, mendapat token |
| GET | `/api/users/current` | ✅ | Ambil profil user |
| PATCH | `/api/users/current` | ✅ | Update profil user |
| DELETE | `/api/users/logout` | ✅ | Logout |

### Contact

| Method | Endpoint | Auth | Keterangan |
|--------|----------|------|------------|
| POST | `/api/contacts` | ✅ | Buat contact baru |
| GET | `/api/contacts` | ✅ | Cari contacts (dengan filter & paginasi) |
| GET | `/api/contacts/:id` | ✅ | Ambil detail contact |
| PUT | `/api/contacts/:id` | ✅ | Update contact |
| DELETE | `/api/contacts/:id` | ✅ | Hapus contact |

### Address

| Method | Endpoint | Auth | Keterangan |
|--------|----------|------|------------|
| POST | `/api/contacts/:contactId/addresses` | ✅ | Buat address |
| GET | `/api/contacts/:contactId/addresses` | ✅ | List semua address |
| GET | `/api/contacts/:contactId/addresses/:addressId` | ✅ | Ambil detail address |
| PUT | `/api/contacts/:contactId/addresses/:addressId` | ✅ | Update address |
| DELETE | `/api/contacts/:contactId/addresses/:addressId` | ✅ | Hapus address |

> **✅ Auth**: Wajib menyertakan header `Authorization: <token>`

---

## Arsitektur

Proyek ini menggunakan pola **layered architecture**:

```
HTTP Request
     │
     ▼
  Handler          ← Menerima request, parsing input, kirim response
     │
     ▼
  Service          ← Business logic, validasi, transformasi data
     │
     ▼
 Repository        ← Query SQL ke database
     │
     ▼
  Database (MySQL)
```

### Penjelasan Setiap Layer

**Model** (`internal/model/`)  
Berisi struct untuk entity database, request body (binding tag), dan response DTO.  
Memisahkan model database dari data yang dikirim ke client — misalnya field `password` tidak pernah dikembalikan ke response.

**Repository** (`internal/repository/`)  
Bertanggung jawab penuh atas akses database. Hanya berisi query SQL — tidak ada logic bisnis.  
Penggunaan `sql.ErrNoRows` untuk membedakan "tidak ditemukan" vs "error database".

**Service** (`internal/service/`)  
Tempat seluruh business logic berada: validasi, hash password, generate token, kalkulasi paginasi.  
Service tidak tahu HTTP — menerima struct request dan mengembalikan struct response.

**Handler** (`internal/handler/`)  
Menghubungkan HTTP dengan service. Bertugas mem-parse request body/param, memanggil service, dan mengembalikan JSON response dengan status code yang sesuai.

**Middleware** (`internal/middleware/`)  
`AuthMiddleware` membaca header `Authorization`, mencari user berdasarkan token di database, dan menyimpan `username` ke `gin.Context`. Handler protected tinggal memanggil `c.GetString("username")`.

---

## Contoh Request (curl)

### Register
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"username":"pzn","password":"rahasia","name":"Programmer Zaman Now"}'
```

### Login
```bash
curl -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d '{"username":"pzn","password":"rahasia"}'
# Response: {"data":{"token":"xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"}}
```

### Get Current User
```bash
curl http://localhost:8080/api/users/current \
  -H "Authorization: <token-dari-login>"
```

### Create Contact
```bash
curl -X POST http://localhost:8080/api/contacts \
  -H "Authorization: <token>" \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Eko","last_name":"Khannedy","email":"eko@pzn.com","phone":"08123456789"}'
```

### Search Contact (dengan filter & paginasi)
```bash
curl "http://localhost:8080/api/contacts?name=Eko&page=1&size=5" \
  -H "Authorization: <token>"
```

### Create Address
```bash
curl -X POST http://localhost:8080/api/contacts/1/addresses \
  -H "Authorization: <token>" \
  -H "Content-Type: application/json" \
  -d '{"street":"Jl. Sudirman","city":"Jakarta","province":"DKI Jakarta","country":"Indonesia","postal_code":"10110"}'
```

### Logout
```bash
curl -X DELETE http://localhost:8080/api/users/logout \
  -H "Authorization: <token>"
```
