# API Spetsifikatsiyasi (Go Backend)

Barcha endpointlar `/api/v1` prefiksi ostida JSON formatida ishlaydi. Himoyalangan yo'llar uchun `Authorization: Bearer <token>` sarlavhasi talab qilinadi.

---

## 1. Autentifikatsiya va Foydalanuvchilar

| Metod | Yo'l | Ruxsat | Tavsifi |
|---|---|---|---|
| `POST` | `/api/v1/auth/register` | Ochiq / Admin | Foydalanuvchini ro'yxatga olish (`age` va `role` bilan) |
| `POST` | `/api/v1/auth/login` | Ochiq | Tizimga kirish |
| `GET` | `/api/v1/me` | Avtorizatsiyalangan | Joriy foydalanuvchi profili (frontend yoshga mos rangni shu yerdan oladi) |
| `POST` | `/api/v1/admin/users` | Admin | Admin tomonidan yangi foydalanuvchi (`host` yoki `guest`) ro'yxatga olish |
| `GET` | `/api/v1/admin/users` | Admin | Foydalanuvchilar ro'yxati |

### Profil javob namunasi (`GET /api/v1/me`)
```json
{
  "id": 12,
  "full_name": "Karimov Azamat",
  "phone": "+998901234567",
  "role": "guest",
  "age": 62
}
```

---

## 2. Sanatoriyalar

| Metod | Yo'l | Ruxsat | Tavsifi |
|---|---|---|---|
| `GET` | `/api/v1/sanatoriums` | Ochiq | Mavjud sanatoriyalar ro'yxati |
| `POST` | `/api/v1/admin/sanatoriums` | Admin | Yangi sanatoriya qo'shish |

---

## 3. Mehmon uylari, Xonalar, Sharoitlar va Lokatsiya

| Metod | Yo'l | Ruxsat | Tavsifi |
|---|---|---|---|
| `GET` | `/api/v1/properties` | Ochiq | Uylarni qidirish, filtrlash va narxlarni solishtirish |
| `GET` | `/api/v1/properties/:id` | Ochiq | Xonadon, xonalar, sharoitlar va aniq lokatsiya haqida to'liq ma'lumot |
| `POST` | `/api/v1/properties` | Admin, Host | Yangi xonadon haqida ma'lumot qo'shish |
| `PUT` | `/api/v1/properties/:id` | Admin, Host (egasi) | Xonadon ma'lumotlari va sharoitlarini yangilash |
| `POST` | `/api/v1/properties/:id/rooms` | Admin, Host (egasi) | Xonadonga alohida xona ma'lumotini qo'shish |
| `PATCH` | `/api/v1/admin/properties/:id/pricing` | Admin | Narxni belgilash yoki yangilash |
| `PATCH` | `/api/v1/admin/properties/:id/location` | Admin | Aniq lokatsiya va tushuntirish (`location_notes`) ni yangilash |

### Narxlarni solishtirish so'rovi (`GET /api/v1/properties`)
Query parametrlari:
- `sanatorium_id` — qaysi sanatoriya atrofidagi uylar
- `min_price`, `max_price` — narx oralig'i
- `amenity_ids` — kerakli sharoitlar (masalan: `1,3,5`)
- `sort` — `price_asc`, `price_desc`, `distance_asc`
- `compare_ids` — bir nechta uyni yonma-yon solishtirish uchun ID lar (masalan: `2,5,8`)

---

## 4. Kunlarni belgilash va o'zgartirish (Bookings)

| Metod | Yo'l | Ruxsat | Tavsifi |
|---|---|---|---|
| `GET` | `/api/v1/properties/:id/availability` | Ochiq | Band qilingan va bo'sh kunlar taqvimi |
| `POST` | `/api/v1/bookings` | Guest, Admin | Kunlarni belgilash (band qilish) |
| `PATCH` | `/api/v1/bookings/:id/dates` | Guest (egasi), Admin | Belgilangan kunlarni o'zgartirish |
| `PATCH` | `/api/v1/bookings/:id/cancel` | Guest (egasi), Admin | Band qilishni bekor qilish |
| `PATCH` | `/api/v1/admin/bookings/:id/connect` | Admin | Xonadon egasi va mijoz aloqasini tasdiqlash, eslatma qoldirish |
| `GET` | `/api/v1/bookings/my` | Avtorizatsiyalangan | Foydalanuvchining o'z bandlovlari (guest yoki host sifatida) |

### Kunlarni o'zgartirish so'rov namunasi (`PATCH /api/v1/bookings/:id/dates`)
```json
{
  "start_date": "2026-12-05",
  "end_date": "2026-12-15"
}
```

### Xatolik kodlari
- `400 Bad Request` — Noto'g'ri sana oralig'i (`end_date < start_date`) yoki majburiy maydon yetishmasligi.
- `401 Unauthorized` — Tizimga kirilmagan.
- `403 Forbidden` — Ushbu rol uchun ruxsat yo'q.
- `409 Conflict` — Tanlangan kunlar allaqachon band qilingan.
