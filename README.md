# Aplikasi 1 — Sistem Data Mahasiswa (React + Go + PostgreSQL)

Technical Test PT Lamda Digitama Indonesia. Frontend murni sebagai *consumer*
API — tidak ada query database di sisi frontend, semua akses data lewat REST
endpoint yang disediakan backend.

## Stack

- **Frontend:** React (Vite), fetch API murni ke backend
- **Backend:** Go (stdlib `net/http`, pakai pattern routing bawaan Go 1.22+ — sengaja tanpa framework berat biar dependency ringan dan gampang dijelaskan saat interview)
- **Database:** PostgreSQL
- **Dokumentasi API:** OpenAPI 3.0 spec + Swagger UI
- **Deployment:** Docker Compose (semua service)

## Menjalankan dengan Docker (cara paling cepat)

```bash
docker compose up --build
```

- Frontend: http://localhost:3000
- Backend API: http://localhost:8080/api
- Swagger UI: http://localhost:8080/swagger/
- Postgres: localhost:5432 (user/pass: `postgres`/`postgres`, db: `mahasiswa_db`)

Schema & seed data jurusan otomatis dijalankan oleh Postgres saat container
pertama kali start (lewat `backend/migrations/*.sql`).

## Menjalankan tanpa Docker (dev mode)

**Backend** (butuh Go 1.22+ dan Postgres jalan lokal):
```bash
cd backend
cp .env.example .env   # sesuaikan kalau perlu
go mod tidy             # download dependency - butuh koneksi internet normal
go run .
```

**Frontend:**
```bash
cd frontend
cp .env.example .env
npm install
npm run dev
```

> Catatan: file Go di repo ini sudah dicek dengan `gofmt` (syntax valid),
> tapi `go mod tidy` belum sempat dijalankan di lingkungan pembuatan scaffold
> ini karena keterbatasan akses jaringan di sandbox tersebut. Jalankan
> `go mod tidy` di mesin kamu (yang punya akses internet normal ke
> proxy.golang.org) — ini langkah standar dan seharusnya lancar.

## Struktur Project

```
app1/
  backend/
    internal/
      config/      konfigurasi dari environment variable
      db/          koneksi Postgres (dengan retry)
      models/      struct data Mahasiswa & Jurusan
      store/       semua SQL query CRUD
      handlers/    HTTP handler tiap endpoint + export
      validation/  validasi input (otoritatif, jangan percaya frontend)
    migrations/    schema + seed data (auto-run oleh Postgres saat init)
    api/           spec OpenAPI + halaman Swagger UI
    main.go
  frontend/
    src/
      api/         satu-satunya tempat frontend manggil backend
      components/  MahasiswaForm, MahasiswaTable
      App.jsx
  docker-compose.yml
```

## Endpoint API

| Method | Path                          | Keterangan                          |
|--------|-------------------------------|--------------------------------------|
| GET    | `/api/mahasiswa?search=`      | List & cari mahasiswa (nama/NIM)     |
| GET    | `/api/mahasiswa/{id}`         | Detail satu mahasiswa                |
| POST   | `/api/mahasiswa`               | Tambah mahasiswa                     |
| PUT    | `/api/mahasiswa/{id}`         | Update mahasiswa                     |
| DELETE | `/api/mahasiswa/{id}`         | Hapus mahasiswa                      |
| GET    | `/api/jurusan`                | List jurusan (sumber dropdown)       |
| GET    | `/api/mahasiswa/export?format=` | Export `excel` / `pdf` / `csv` / `json` |

Detail request/response lengkap: buka Swagger UI di `/swagger/` saat backend jalan.

## Validasi

- Semua field wajib tidak boleh kosong
- Umur harus di antara 1–99
- NIM harus unik (dicek lewat unique constraint di DB, di-handle jadi HTTP 409)
- Format tanggal lahir: `YYYY-MM-DD`
- Jurusan wajib dipilih dari dropdown (relasi ke tabel `jurusan`, bukan input bebas) — Fakultas & Jenjang otomatis ikut dari jurusan yang dipilih

## Nilai Tambah yang Sudah Diimplementasikan

- ✅ Export data: Excel, PDF, CSV, JSON
- ✅ Validasi input (backend, otoritatif)
- ⏳ Deploy ke minikube — manifest k8s menyusul terpisah (lihat `CLAUDE.md` bagian minikube)

## Yang Perlu Dicek Sebelum Demo/Submit

- [ ] `go mod tidy` di backend berjalan tanpa error
- [ ] `docker compose up --build` jalan bersih dari awal (hapus volume `pgdata` dulu kalau mau test dari kondisi kosong: `docker compose down -v`)
- [ ] Coba tiap tombol: Save, Update, Delete, Reset, Search, 4 tombol export
- [ ] Screenshot Swagger UI dan aplikasi jalan untuk bahan PPT
