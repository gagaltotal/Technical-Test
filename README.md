# Inventory & Purchasing System — Technical Test

Project ini dibuat untuk memenuhi kebutuhan tes teknis Backend & Frontend dengan fitur:

- JWT Authentication
- CRUD Master Data (Items & Suppliers)
- Purchasing Transaction (ACID + Stock Update)
- Pagination
- Role Admin
- Webhook Integration
- jQuery + Tailwind + SweetAlert UI

---

## Tech Stack

### Backend
- Golang
- Fiber
- GORM
- MySQL
- JWT
- Webhook HTTP POST

### Frontend
- jQuery (AJAX & DOM)
- Tailwind CSS
- SweetAlert2

---

## Project Structure

```
backend/
frontend/
README.md
```

---

# Backend Setup

### Install dependencies

```bash
go mod tidy
```

### Create database

```sql
CREATE DATABASE technical_test;
```

### Create `.env`

```
APP_PORT=3000

DB_HOST=127.0.0.1
DB_USER=root
DB_PASS=
DB_NAME=technical_test
DB_PORT=3306

JWT_SECRET=supersecret
WEBHOOK_URL=http://localhost:4000/webhook/purchase
```

### Run backend

```bash
cd backend
go run main.go
```

---

## Auto Migration & Seeder

Saat pertama dijalankan, sistem otomatis:

- Migrate tabel
- Seed data awal:
  - Admin user
  - Sample items
  - Sample suppliers

### Default Admin

```
username: admin
password: admin123
```

---

# API Endpoints

Base URL:

```
http://localhost:3000
```

---

## Public Endpoints (No JWT)

| Endpoint | Method | Description |
|---|---|---|
| `/register` | POST | Register user |
| `/login` | POST | Login & get JWT |
| `/items?page=1&limit=5` | GET | List items with pagination |

---

## Protected Endpoints (JWT Required)

Middleware: **Protected**

| Endpoint | Method | Description |
|---|---|---|
| `/logout` | POST | Logout & revoke token |
| `/purchase` | POST | Create purchasing transaction |
| `/purchase/:id` | GET | Purchase detail |
| `/supplier` | GET | List suppliers for purchase form |

### Create Purchase Payload

```json
{
  "supplier_id": 1,
  "items": [
    { "item_id": 1, "qty": 3 },
    { "item_id": 2, "qty": 5 }
  ]
}
```

> Harga & total dihitung oleh backend (tidak dari frontend)

---

## Admin Only Endpoints

Middleware: **AdminOnly**

### Items CRUD

| Endpoint | Method | Description |
|---|---|---|
| `/items` | POST | Create item |
| `/items/:id` | GET | Item detail |
| `/items/:id` | PUT | Update item |
| `/items/:id` | DELETE | Delete item |

### Suppliers CRUD

| Endpoint | Method | Description |
|---|---|---|
| `/suppliers` | GET | List suppliers |
| `/suppliers/:id` | GET | Supplier detail |
| `/suppliers` | POST | Create supplier |
| `/suppliers/:id` | PUT | Update supplier |
| `/suppliers/:id` | DELETE | Delete supplier |

### Purchases Monitoring

| Endpoint | Method | Description |
|---|---|---|
| `/purchases` | GET | List all purchases |
| `/purchases/:id` | GET | Purchase detail |

---

## Pagination Response Format

```json
{
  "data": [],
  "meta": {
    "page": 1,
    "limit": 5,
    "total_data": 23,
    "total_page": 5
  }
}
```

Frontend menggunakan informasi ini untuk kontrol pagination.

---

## Webhook Integration

Setelah transaksi berhasil, backend mengirim HTTP POST ke:

```
WEBHOOK_URL
```

Untuk testing webhook:

```bash
cd webhook-server
go run main.go
```

---

# Frontend Setup

Frontend berupa static HTML.

Jalankan:

```bash
npx http-server frontend -p 5500
```

Akses:

```
http://localhost:5500/login.html
```

---

## Frontend Features

- Login & Register
- JWT disimpan di `localStorage`
- Route guard di `app.js`
- Dashboard inventory dengan pagination
- Create purchase dengan cart (tanpa refresh)
- Purchase detail page
- Admin panel:
  - CRUD Items (modal edit)
  - CRUD Suppliers
- SweetAlert untuk error & success handling

---

## Role System

| Role | Access |
|---|---|
| User | Dashboard, Create Purchase |
| Admin | + CRUD Items & Suppliers, Monitoring Purchases |

---

## Quick Test Flow

1. Login sebagai admin
2. Buka Admin Items → CRUD
3. Buka Admin Suppliers → CRUD
4. Buat transaksi di halaman Purchase
5. Cek webhook menerima data
6. Cek stock item otomatis berkurang

---

## Important Notes

- Semua perhitungan harga & total dilakukan di backend.
- Frontend hanya mengirim `item_id` dan `qty`.
- Menggunakan database transaction (ACID) untuk konsistensi data.

---

**Project ini dibuat dengan struktur clean code dan sederhana.**