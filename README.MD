# Digital Wallet API (Go Clean Architecture)

Simple Backend Service untuk simulasi Digital Wallet (Dompet Digital). Aplikasi ini dibangun menggunakan **Golang**, **Gin Framework**, dan **PostgreSQL**, menerapkan prinsip **Clean Architecture** dan **Atomic Database Transactions** untuk menjamin integritas data (mencegah *race condition*).

## Prerequisites (Prasyarat)

Pastikan di komputer Anda sudah terinstall:
- **Go** (versi 1.18 ke atas)
- **PostgreSQL**
- **Git**

## Setup & Installation

Ikuti langkah-langkah berikut untuk menjalankan aplikasi di local machine Anda.

### 1. Clone Repository
```bash
git clone https://github.com/muhammadathallahaidane/ewallet-test
cd ke direktori tempat anda clone (misal ewallet-test)
```

### 2. Setup Database
```bash
1. Buka terminal atau GUI Database Anda (pgAdmin/DBeaver).
2. Buat database baru (misal: ewallet_db).
3. Jalankan script SQL yang ada di file migration.sql
```

### 3. Konfigurasi Environment
```bash
Buat file baru bernama .env di root folder project, lalu copy isi dari env.example dan sesuaikan dengan settingan database lokal Anda.
```

### 4. Install Depedencies & Run Aplikasi
```bash
go mod tidy
go run main.go
```

## API Docs
Base URL: http://localhost:8080/api

### Get Wallet Balance
```
URL         : /balance/:user_id
Method      : GET
URL Params  : string
```

### Withdraw Balance
```
URL             : /withdraw
Method          : POST
Request Body    : user_id   : string
                  amount    : amount
```