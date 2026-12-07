# Sanatoriyalar atrofidagi Mehmon uylari — Loyiha hujjatlari

Ushbu hujjatlar to'plami [SPEC.md](../SPEC.md) asosida ishlab chiqilgan bo'lib, sanatoriyalar atrofida joylashgan mehmon uylari va xonadonlarni topish, taqqoslash hamda band qilish tizimining texnik va funksional spetsifikatsiyasini o'z ichiga oladi.

---

## Loyiha maqsadi

Sanatoriyaga davolanish uchun kelgan fuqarolarga **sanatoriya yo'llanmasi (putyovka) uchun navbat kutmasdan**, sanatoriya atrofidagi qulay mehmon uylari va xonadonlarda turib davolanish imkoniyatini yaratish.

### Asosiy muammo va yechim
- **Muammo:** Sanatoriyalarda yotoq joylari cheklanganligi sababli navbat kutishga to'g'ri keladi, hududdagi xususiy uylarning sharoiti, aniq joylashuvi va narxlari haqida yagona ishonchli ma'lumot mavjud emas.
- **Yechim:** Hududdagi mehmon uylarini bitta minimalist platformada jamlash, sharoitlar va narxlarni solishtirish, aniq lokatsiyani ko'rsatish hamda admin ko'magida xonadon egasi va mijozni bog'lash.

---

## Asosiy imkoniyatlar

| Imkoniyat | Tavsifi |
|---|---|
| **Navbatsiz davolanish** | Sanatoriya yo'llanmasiga navbat kutmay, yaqin atrofdagi uylarda yashab muolaja olish |
| **Sharoitlar katalogi** | Har bir hudud va xonadondagi qulayliklar (sharoitlar) haqida batafsil ma'lumot |
| **Narxlarni solishtirish** | Hududdagi xona va uylar narxlarini qulay tarzda taqqoslash |
| **Aniq lokatsiya** | Sanatoriyaga nisbatan masofa va aniq manzil/lokatsiya ma'lumotlari |

---

## Texnologiyalar steki

- **Backend:** Go (Golang)
- **Frontend:** Svelte
- **Ma'lumotlar bazasi:** SQLite

---

## Hujjatlar mundarijasi

1. [Tizim arxitekturasi](architecture.md) — Go, Svelte va SQLite asosidagi tizim tuzilmasi va komponentlar aloqasi.
2. [Rollar va foydalanuvchi oqimlari](roles-and-flows.md) — Admin, ijaraga beruvchi va ijaraga oluvchilarning vakolatlari va jarayonlari.
3. [Ma'lumotlar bazasi sxemasi](database.md) — SQLite jadvallari, bog'lanishlar (ER diagramma) va ustunlar tavsifi.
4. [API spetsifikatsiyasi](api.md) — Backend REST API endpointlari va so'rov/javob namunalari.
5. [Dizayn tizimi va UI/UX](design-system.md) — Minimalizm, yirik shriftlar, to'q/kontrastli ranglar va foydalanuvchi yoshiga qarab moslashuvchi rang palitrasi.

---

## Aniqlashtirish kerak bo'lgan jihatlar (`SPEC.md` bo'yicha)

[SPEC.md](../SPEC.md) dagi ayrim bandlar keyingi bosqichda aniqlik kiritishni talab qiladi:
- **Admin vakolati:** `Narxlarni belgilash yoki ...` bandi oxirigacha yozilmagan (ehtimol *narxlarni tahrirlash / tasdiqlash / chegirma belgilash* nazarda tutilgan).
- **Yoshga qarab dizayn:** Foydalanuvchi yosh toifalari (masalan: yoshlar, o'rta yosh, keksalar) va ularga mos aniq rang palitralari qiymatlari tasdiqlanishi lozim.
- **Lokatsiya formati:** Xarita integratsiyasi (masalan, OpenStreetMap/Leaflet, Google Maps, Yandex Maps) yoki koordinata/mo'ljal matni ko'rinishida bo'lishi aniqlashtirilishi kerak.
- **Kunlik band qilish modeli:** Xonadon to'liq ijaraga beriladimi yoki alohida xonalar kesimida ham band qilinadimi (har ikkala holat database sxemasida inobatga olingan).
