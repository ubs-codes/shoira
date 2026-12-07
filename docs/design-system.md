# Dizayn tizimi va UI/UX talablari

`SPEC.md` ning `# Dizayn` bo'limida 4 ta asosiy tamoyil belgilangan:
1. **Foydalanuvchilarning yoshiga qarab ranglar o'zgarishi**
2. **Shriftlar kattaligi**
3. **Ranglarning to'qligi**
4. **Minimalizmdan foydalanish**

Sanatoriyaga davolanishga keluvchilar orasida yoshi katta foydalanuvchilar ko'p bo'lgani sababli interfeys ko'rishga qulay, sodda va chalg'ituvchi unsurlardan xoli bo'lishi shart.

---

## 1. Minimalizm tamoyillari
- Har bir ekranda faqat asosiy harakatga fokus (masalan: *Sanatoriya tanlash -> Narx/Sharoit ko'rish -> Kun belgilash*).
- Ortiqcha animatsiyalar, murakkab menyular va bezakli ikonkalardan voz kechish.
- Ma'lumotlarni aniq kartochkalar va taqqoslash jadvallari shaklida berish.
- Bo'shliq (whitespace) dan unumli foydalanib, elementlarni bir-biridan yaqqol ajratish.

---

## 2. Shriftlar kattaligi (Tipografiya)
Kichik matnlarni o'qish qiyinligini bartaraf etish uchun bazaviy shrift o'lchami odatiy saytlardan kattaroq qilib belgilanadi:

| Element | O'lchami | Og'irligi |
|---|---|---|
| Bazaviy asosiy matn (`body`) | `18px` – `20px` | `400` / `500` |
| Muhim ma'lumot / Narx | `22px` – `26px` | `700` |
| Bo'lim sarlavhalari (`h2`) | `28px` – `32px` | `700` |
| Asosiy sarlavha (`h1`) | `36px` – `40px` | `800` |
| Tugma matnlari (`button`) | `18px` – `20px` | `600` |

- Qatorlar orasidagi masofa (`line-height`): kamida `1.5` – `1.6`.
- Bosish maydonlari (tugma va havolalar): kamida `48px` balandlikda.

---

## 3. Ranglarning to'qligi va Kontrast
- Oq fonda xira kulrang matnlar ishlatilmaydi.
- Matn va fon o'rtasidagi kontrast kamida **WCAG AA (4.5:1)**, muhim tugmalar va katta yoshdagi foydalanuvchilar uchun **WCAG AAA (7:1)** darajasida bo'lishi maqsadga muvofiq.
- Asosiy urg'u ranglari to'q va yaqqol ajralib turadigan bo'ladi.

---

## 4. Yoshga qarab ranglar o'zgarishi (Adaptiv Palitra)

Foydalanuvchi profilidagi `age` maydoni asosida Svelte ilovasi root elementga (`<html data-age-group="...">`) atribut qo'yadi va CSS o'zgaruvchilar avtomatik almashadi. Agar foydalanuvchi tizimga kirmagan bo'lsa, neytral-to'q standart mavzu qo'llaniladi.

### Tavsiya etiladigan yosh toifalari (aniqlashtirish uchun namuna)

| Yosh toifasi | `data-age-group` | Asosiy ranglar xususiyati | Maqsad |
|---|---|---|---|
| **18–35 yosh** (Yoshlar) | `young` | To'q zumrad / to'q ko'k urg'u, zamonaviy toza fon | Zamonaviy va tezkor interfeys |
| **36–55 yosh** (O'rta yosh) | `adult` | To'q moviy / to'q yashil, kuchaytirilgan chegara chiziqlari | Ishonchli, ko'zni charchatmaydigan muvozanat |
| **56+ yosh** (Keksalar) | `senior` | Maksimal kontrast (qora/to'q ko'k matn, oq/iliq och fon, to'q to'q sariq/yashil tugmalar) + yanada yirikroq shrift | Ko'rish qobiliyati pasaygan foydalanuvchilar uchun maksimal aniqlik |

### CSS o'zgaruvchilar namunasi (`app.css`)

```css
:root {
  --bg-page: #ffffff;
  --bg-card: #f4f6f8;
  --text-main: #111827;
  --accent-primary: #0f5132;
  --accent-secondary: #084298;
  --border-color: #6c757d;
  --font-base: 18px;
}

:root[data-age-group="young"] {
  --accent-primary: #0d6efd;
  --accent-secondary: #198754;
  --bg-card: #f0f4ff;
}

:root[data-age-group="adult"] {
  --accent-primary: #0a58ca;
  --accent-secondary: #146c43;
  --bg-card: #eef2f5;
  --font-base: 19px;
}

:root[data-age-group="senior"] {
  --bg-page: #ffffff;
  --bg-card: #fff9e6;
  --text-main: #000000;
  --accent-primary: #003566;
  --accent-secondary: #9b2226;
  --border-color: #000000;
  --font-base: 21px;
}
```

---

## 5. Narxlarni solishtirish va Lokatsiya UI qoidalari
- **Narxlarni solishtirish:** 2–3 ta uyni yonma-yon ustunlarda solishtirish (Kunlik narx, Sanatoriyagacha masofa, Asosiy sharoitlar).
- **Aniq lokatsiya:** Xaritadagi nuqta bilan birga inson tushunadigan aniq matnli mo'ljal ham katta shriftda ko'rsatiladi (masalan: *"Sanatoriya markaziy darvozasidan 200 metr chapda"*).
