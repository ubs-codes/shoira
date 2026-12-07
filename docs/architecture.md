# Tizim arxitekturasi

Ushbu hujjat **Go + Svelte + SQLite** texnologiyalariga asoslangan mehmon uylari ilovasining umumiy texnik arxitekturasini belgilaydi.

---

## Umumiy tuzilma

Ilova sodda, tez va yengil **monolit (single-binary yoki backend + static SPA)** arxitekturasida qurilishi tavsiya etiladi. Bu SQLite bilan ishlashda ortiqcha infratuzilma xarajatlarini kamaytiradi va minimalist talablarga mos keladi.

```mermaid
flowchart LR
    U["Foydalanuvchi Brauzeri (Svelte SPA)"] -->|HTTP / JSON API| API["Go Backend (HTTP Server)"]
    API -->|Auth & Role Middleware| SVC["Biznes Mantiq (Services)"]
    SVC -->|SQL So'rovlar| DB[("SQLite Ma'lumotlar Bazasi")]
    API -->|Statik fayllar / Rasmlar| FS["Lokal Fayl Tizimi (uploads/)"]
```

---

## Komponentlar

### 1. Frontend — Svelte
- **Vazifasi:** Foydalanuvchi interfeysi, narxlarni solishtirish, sharoitlarni ko'rish, kunlarni belgilash/o'zgartirish, admin boshqaruv paneli.
- **Dizayn mexanizmi:** Foydalanuvchi profilidagi `yosh` (yoki yosh toifasi) asosida CSS custom properties (o'zgaruvchilar) dinamik ravishda yangilanadi.
- **Aloqa:** Backend bilan JSON formatidagi REST API orqali ishlaydi.

### 2. Backend — Go
- **Vazifasi:**
  - Foydalanuvchilarni ro'yxatga olish va autentifikatsiya (JWT yoki cookie sessiya).
  - Rollar bo'yicha ruxsatlarni tekshirish (`admin`, `host`, `guest`).
  - Xonadon va xonalar, ularning sharoitlari, narxlari hamda aniq lokatsiyalarini boshqarish.
  - Band qilish kunlarini tekshirish (band kunlar kesishmasligini nazorat qilish).
  - Admin va ijaraga beruvchi/oluvchi o'rtasidagi aloqa va tayinlash jarayonlarini yuritish.

### 3. Ma'lumotlar bazasi — SQLite
- **Vazifasi:** Barcha tizim ma'lumotlarini bitta faylda saqlash (`app.db`).
- **Tavsiya etilgan sozlamalar:**
  - `PRAGMA journal_mode = WAL;` — parallel o'qish va yozish samaradorligini oshirish uchun.
  - `PRAGMA foreign_keys = ON;` — jadvallar o'rtasidagi bog'liqlik butunligini saqlash uchun.

---

## Tavsiya etiladigan loyiha papkalar tuzilmasi

```text
shoira/
├── SPEC.md
├── docs/                   # Loyiha hujjatlari
├── backend/
│   ├── cmd/server/main.go  # Kirish nuqtasi
│   ├── internal/
│   │   ├── config/         # Konfiguratsiya (port, DB yo'li)
│   │   ├── db/             # SQLite ulanish va migratsiyalar
│   │   ├── models/         # Ma'lumot modellari
│   │   ├── handlers/       # HTTP handlerlar
│   │   ├── middleware/     # Auth va RBAC (rol tekshiruvi)
│   │   └── services/       # Biznes mantiq
│   ├── migrations/         # SQL migratsiya fayllari
│   └── go.mod
└── frontend/
    ├── src/
    │   ├── lib/
    │   │   ├── api/        # Backend bilan ishlovchi funksiyalar
    │   │   ├── stores/     # Auth va yoshga mos mavzu (theme) holati
    │   │   └── components/ # Qayta ishlatiluvchi Svelte komponentlar
    │   ├── routes/         # Sahifalar (Bosh sahifa, Taqqoslash, Admin va b.)
    │   └── app.css         # Global CSS o'zgaruvchilar (shrift va ranglar)
    └── package.json
```

---

## Asosiy ma'lumotlar oqimi

```mermaid
sequenceDiagram
    actor Guest as Ijaraga oluvchi
    participant UI as Svelte UI
    participant Go as Go Backend
    participant DB as SQLite

    Guest->>UI: Sanatoriya atrofidagi uylarni qidirish
    UI->>Go: GET /api/properties?sanatorium_id=1&sort=price_asc
    Go->>DB: SELECT properties + rooms + amenities + locations
    DB-->>Go: Ro'yxat
    Go-->>UI: JSON javob (narxlar va sharoitlar bilan)
    UI-->>Guest: Minimalist ro'yxat va narxlarni solishtirish jadvali

    Guest->>UI: Kunlarni tanlash va band qilish
    UI->>Go: POST /api/bookings
    Go->>DB: Kunlar bo'shligini tekshirish va saqlash
    DB-->>Go: Tasdiq
    Go-->>UI: Booking ID va admin/uy egasi aloqa ma'lumotlari
```
