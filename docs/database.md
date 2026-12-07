# Ma'lumotlar bazasi sxemasi (SQLite)

Ushbu hujjat `SPEC.md` talablaridan kelib chiqib SQLite ma'lumotlar bazasi uchun tavsiya etiladigan jadvallar tuzilmasini belgilaydi.

---

## ER Diagramma

```mermaid
erDiagram
    USERS ||--o{ PROPERTIES : "owns (host)"
    SANATORIUMS ||--o{ PROPERTIES : "nearby"
    PROPERTIES ||--o{ ROOMS : "contains"
    PROPERTIES ||--o{ PROPERTY_AMENITIES : "has"
    AMENITIES ||--o{ PROPERTY_AMENITIES : "linked"
    USERS ||--o{ BOOKINGS : "books (guest)"
    USERS ||--o{ BOOKINGS : "manages (admin)"
    PROPERTIES ||--o{ BOOKINGS : "reserved"
    ROOMS ||--o{ BOOKINGS : "reserved_room"

    USERS {
        int id PK
        string full_name
        string phone UK
        string password_hash
        string role
        int age
        datetime created_at
    }

    SANATORIUMS {
        int id PK
        string name
        string region
        string address
        real latitude
        real longitude
    }

    PROPERTIES {
        int id PK
        int host_id FK
        int sanatorium_id FK
        string title
        string description
        string exact_address
        string location_notes
        real latitude
        real longitude
        int distance_meters
        int price_per_day
        boolean is_active
    }

    ROOMS {
        int id PK
        int property_id FK
        string name
        int capacity
        int price_per_day
        string description
    }

    AMENITIES {
        int id PK
        string name
        string icon
    }

    PROPERTY_AMENITIES {
        int property_id FK
        int amenity_id FK
        string details
    }

    BOOKINGS {
        int id PK
        int property_id FK
        int room_id FK
        int guest_id FK
        int assigned_by_admin_id FK
        date start_date
        date end_date
        string status
        string admin_note
        datetime created_at
        datetime updated_at
    }
```

---

## Jadvallar tavsifi va SQLite DDL

### 1. `users` — Foydalanuvchilar
Foydalanuvchining roli hamda **yoshiga qarab dizayn ranglarini o'zgartirish** talabi uchun `age` maydoni saqlanadi.

```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    full_name TEXT NOT NULL,
    phone TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'host', 'guest')),
    age INTEGER CHECK (age > 0 AND age < 120),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### 2. `sanatoriums` — Sanatoriyalar
Mehmon uylari qaysi sanatoriya atrofida joylashganini ko'rsatish va masofani hisoblash uchun.

```sql
CREATE TABLE sanatoriums (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    region TEXT NOT NULL,
    address TEXT NOT NULL,
    latitude REAL,
    longitude REAL
);
```

### 3. `properties` — Mehmon uylari / Xonadonlar
Aniq lokatsiya, tushuntirish matni (`location_notes`), sanatoriyagacha bo'lgan masofa va kunlik narxni saqlaydi.

```sql
CREATE TABLE properties (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    host_id INTEGER NOT NULL REFERENCES users(id),
    sanatorium_id INTEGER NOT NULL REFERENCES sanatoriums(id),
    title TEXT NOT NULL,
    description TEXT,
    exact_address TEXT NOT NULL,
    location_notes TEXT, -- Admin tomonidan aniq lokatsiyani tushuntirish
    latitude REAL NOT NULL,
    longitude REAL NOT NULL,
    distance_meters INTEGER,
    price_per_day INTEGER NOT NULL, -- So'mda (masalan, 150000)
    is_active INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### 4. `rooms` — Xonalar (ixtiyoriy, xona kesimida ijaraga berilganda)
Ijaraga beruvchi alohida xona haqida ma'lumot berganda ishlatiladi.

```sql
CREATE TABLE rooms (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    property_id INTEGER NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    capacity INTEGER NOT NULL DEFAULT 1,
    price_per_day INTEGER NOT NULL,
    description TEXT
);
```

### 5. `amenities` va `property_amenities` — Sharoitlar
Har bir xonadonning sharoitlarini (Wi-Fi, konditsioner, oshxona, issiq suv, hovli va h.k.) tizimli solishtirish uchun.

```sql
CREATE TABLE amenities (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    icon TEXT
);

CREATE TABLE property_amenities (
    property_id INTEGER NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    amenity_id INTEGER NOT NULL REFERENCES amenities(id) ON DELETE CASCADE,
    details TEXT, -- Sharoit haqida qo'shimcha tushuntirish
    PRIMARY KEY (property_id, amenity_id)
);
```

### 6. `bookings` — Band qilish / Kunlar jadvali
Ijaraga oluvchi yoki Admin tomonidan kunlarni belgilash va o'zgartirish, shuningdek Adminning uy egasi bilan foydalanuvchini bog'lash qaydlari (`admin_note`, `assigned_by_admin_id`) saqlanadi.

```sql
CREATE TABLE bookings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    property_id INTEGER NOT NULL REFERENCES properties(id),
    room_id INTEGER REFERENCES rooms(id), -- NULL bo'lsa butun xonadon
    guest_id INTEGER NOT NULL REFERENCES users(id),
    assigned_by_admin_id INTEGER REFERENCES users(id),
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'cancelled', 'completed')),
    admin_note TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    CHECK (end_date >= start_date)
);
```

---

## Indekslar (Tezkor qidiruv va narx solishtirish uchun)

```sql
CREATE INDEX idx_properties_sanatorium_price ON properties(sanatorium_id, price_per_day);
CREATE INDEX idx_bookings_dates ON bookings(property_id, room_id, start_date, end_date);
CREATE INDEX idx_users_role ON users(role);
```
