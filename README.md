# Inventory API

REST API untuk manajemen inventory menggunakan Go dan PostgreSQL.

## Tech Stack

- Go (net/http)
- PostgreSQL
- Docker (coming soon)

## Endpoints

| Method | Endpoint       | Description        |
| ------ | -------------- | ------------------ |
| GET    | /products      | Ambil semua produk |
| GET    | /products?id=1 | Ambil produk by ID |
| POST   | /products      | Buat produk baru   |
| PUT    | /products?id=1 | Update produk      |
| DELETE | /products?id=1 | Hapus produk       |

## Cara Jalankan

1. Clone repo ini
2. Setup PostgreSQL dan buat tabel:
   \```sql
   CREATE TABLE products (
   id SERIAL PRIMARY KEY,
   name VARCHAR(100) NOT NULL,
   price INT NOT NULL,
   stock INT NOT NULL DEFAULT 0,
   created_at TIMESTAMP DEFAULT NOW()
   );
   \```
3. Sesuaikan connection string di `main.go`
4. Jalankan:
   \```bash
   go run main.go
   \```
