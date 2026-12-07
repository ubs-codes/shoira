# Rollar va foydalanuvchi oqimlari

`SPEC.md` talablariga ko'ra tizimda **3 ta asosiy rol** mavjud:
1. **Admin**
2. **Foydalanuvchi: Ijaraga beruvchilar** (Xonadon egalari)
3. **Foydalanuvchi: Ijaraga oluvchilar** (Mijozlar / Davolanuvchilar)

---

## Rollar va vakolatlar matritsasi

| Funksiya / Imkoniyat | Admin | Ijaraga beruvchi | Ijaraga oluvchi |
|---|:---:|:---:|:---:|
| Foydalanuvchilarni ro'yxatga olish | Ha | Cheklangan (o'zi) | Cheklangan (o'zi) |
| Xonadon/xona haqida ma'lumot kiritish va berish | Ha | Ha | Yo'q |
| Sharoitlarni kiritish / tushuntirish | Ha | Ha | Ko'rish |
| Aniq lokatsiyani kiritish va tushuntirish | Ha | Kiritish | Ko'rish |
| Narxlarni belgilash / tahrirlash | Ha | Taklif kiritish | Ko'rish / Solishtirish |
| Kunlarni belgilash | Ha | Ko'rish / Tasdiqlash | Ha |
| Kunlarni o'zgartirish | Ha | Yo'q (yoki kelishuv bilan) | Ha |
| Xonadon egasi va mijoz aloqasini ta'minlash | Ha | Ishtirokchi | Ishtirokchi |

---

## Har bir rolning batafsil vazifalari

### 1. Admin
Tizimning markaziy muvofiqlashtiruvchisi hisoblanadi:
- **Aloqani ta'minlash:** Xonadon egalari bilan ijaraga oluvchilar o'rtasidagi muloqot va kelishuvni yo'lga qo'yish (tanimlash/bog'lash).
- **Aniq lokatsiyani tushuntirish:** Mijozlarga xonadonning sanatoriyaga nisbatan aniq joylashuvi, borish yo'llari va mo'ljallarni tushuntirish.
- **Xonadonlar haqida ma'lumot berish:** Mavjud xonadonlar, xonalar soni va holati bo'yicha to'liq ma'lumot taqdim etish.
- **Sharoitlarni tushuntirish:** Issiq/sovuq suv, isitish, oshxona, Wi-Fi, sanuzel va boshqa sharoitlar haqida tushuntirish berish.
- **Kunlar belgilash:** Mijozning kelish va ketish kunlarini tizimda belgilash va band qilish jadvalini boshqarish.
- **Foydalanuvchilarni ro'yxatga olish:** Yangi ijaraga beruvchilar va ijaraga oluvchilarni tizimga kiritish.
- **Narxlarni belgilash:** Kunlik yoki davr bo'yicha narxlarni belgilash (va zarur bo'lganda yangilash).

### 2. Foydalanuvchi: Ijaraga beruvchilar
- **Xona yoki xonadon haqida ma'lumot berish:**
  - Uy yoki alohida xona tavsifi, sig'imi va sharoitlarini kiritish/yangilash.
  - Bo'sh kunlar va uy holati haqida admin hamda mijozlarga aniq ma'lumot berish.

### 3. Foydalanuvchi: Ijaraga oluvchilar
- **Qidirish va solishtirish:** Sanatoriyalar atrofidagi uylarning sharoitlari, narxlari va aniq lokatsiyasini ko'rish hamda solishtirish.
- **Kunini belgilash yoki o'zgartirish:**
  - Davolanish muddatiga mos kelish/ketish kunlarini belgilash.
  - Reja o'zgarganda tanlangan kunlarni tizim orqali o'zgartirish (bo'sh kunlar mavjud bo'lsa).

---

## Asosiy jarayonlar oqimi

```mermaid
stateDiagram-v2
    [*] --> RoyxatdanOtish: Admin yoki foydalanuvchi ro'yxatga oladi
    RoyxatdanOtish --> UyQoshish: Ijaraga beruvchi / Admin uy ma'lumotlarini kiritadi
    UyQoshish --> NarxVaLokatsiya: Admin narx, sharoit va aniq lokatsiyani tasdiqlaydi
    NarxVaLokatsiya --> KatalogdaKorinish: Ijaraga oluvchi narx va sharoitlarni solishtiradi
    KatalogdaKorinish --> KunBelgilash: Ijaraga oluvchi yoki Admin kun belgilaydi
    KunBelgilash --> AloqaVaTasdiq: Admin uy egasi va mijozni bog'laydi
    AloqaVaTasdiq --> KunOzgartirish: Zarurat bo'lsa kun o'zgartiriladi
    KunOzgartirish --> AloqaVaTasdiq
    AloqaVaTasdiq --> [*]
```
