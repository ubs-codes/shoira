# Sanatoriyalar atrofidagi Mehmon uylari

[SPEC.md](SPEC.md) va [docs/](docs/README.md) asosida yaratilgan **Go + Svelte + SQLite** ilovasi.

## Tuzilma

- `backend/` — Go REST API va SQLite ma'lumotlar bazasi (`modernc.org/sqlite` orqali CGO-siz ishlaydi).
- `frontend/` — Svelte 5 + Vite interfeysi (minimalizm, katta shriftlar, to'q ranglar va yoshga qarab o'zgaruvchi rang palitrasi).
- `docs/` — texnik va funksional hujjatlar.

## Ishga tushirish

### 1. Backend (Go 1.22+ talab qilinadi)

```bash
cd backend
go mod tidy
go run ./cmd/server
```

Server `http://localhost:8080` da ishga tushadi va `./data/shoira.db` SQLite bazasini avtomatik yaratib, boshlang'ich demo ma'lumotlarni kiritadi.

### 2. Frontend (Svelte)

```bash
cd frontend
npm install
npm run dev
```

Brauzerda `http://localhost:5173` manzilini oching (`/api` so'rovlari avtomatik `localhost:8080` ga yo'naltiriladi).

Agar `npm run build` bajarilsa, `backend` `frontend/dist` papkasidagi tayyor fayllarni ham to'g'ridan-to'g'ri `http://localhost:8080` orqali uzatadi.

## Demo foydalanuvchilar

| Rol | Telefon | Parol | Yosh |
|---|---|---|---|
| Admin | `+998901000001` | `admin123` | 34 |
| Ijaraga beruvchi | `+998901000002` | `123456` | 52 |
| Ijaraga oluvchi | `+998901000004` | `123456` | 65 |
| Ijaraga oluvchi | `+998901000005` | `123456` | 27 |
