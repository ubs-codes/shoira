<script>
  import { onMount } from 'svelte';
  import { api, formatSom } from '../api.js';

  let { sanatoriums = [], amenities = [], properties = [], onRefresh } = $props();

  let users = $state([]);
  let msg = $state('');
  let err = $state('');

  // 1. User registration by Admin
  let uName = $state('');
  let uPhone = $state('');
  let uPass = $state('123456');
  let uRole = $state('guest');
  let uAge = $state(45);

  // 2. Pricing update
  let pricePropId = $state('');
  let newPrice = $state(150000);

  // 3. Exact location update
  let locPropId = $state('');
  let locAddr = $state('');
  let locNotes = $state('');
  let locLat = $state(41.07);
  let locLng = $state(71.82);
  let locDist = $state(200);

  // 4. Assign booking days
  let bookPropId = $state('');
  let bookRoomId = $state('');
  let bookGuestId = $state('');
  let bookStart = $state('');
  let bookEnd = $state('');
  let bookNote = $state('');

  // 5. Create sanatorium
  let sanName = $state('');
  let sanRegion = $state('');
  let sanAddr = $state('');
  let sanLat = $state(41.0);
  let sanLng = $state(69.2);

  // 6. Edit property info & amenities
  let editPropId = $state('');
  let editSanId = $state('');
  let editTitle = $state('');
  let editDesc = $state('');
  let editAmenities = $state({});

  let selectedBookProp = $derived(properties.find((p) => String(p.id) === String(bookPropId)) || null);

  async function loadUsers() {
    try {
      users = await api.adminListUsers();
    } catch (e) {
      err = e.message;
    }
  }

  onMount(() => {
    loadUsers();
  });

  $effect(() => {
    if (properties.length > 0) {
      if (!pricePropId) {
        pricePropId = String(properties[0].id);
        newPrice = properties[0].price_per_day;
      }
      if (!locPropId) {
        locPropId = String(properties[0].id);
        syncLocFields(properties[0].id);
      }
      if (!bookPropId) {
        bookPropId = String(properties[0].id);
      }
      if (!editPropId) {
        editPropId = String(properties[0].id);
        syncEditFields(properties[0].id);
      }
    }
  });

  $effect(() => {
    const guests = users.filter((u) => u.role === 'guest');
    if (!bookGuestId && guests.length > 0) {
      bookGuestId = String(guests[0].id);
    }
  });

  function syncLocFields(id) {
    const p = properties.find((x) => String(x.id) === String(id));
    if (p) {
      locAddr = p.exact_address;
      locNotes = p.location_notes;
      locLat = p.latitude;
      locLng = p.longitude;
      locDist = p.distance_meters;
    }
  }

  function syncEditFields(id) {
    const p = properties.find((x) => String(x.id) === String(id));
    if (p) {
      editSanId = String(p.sanatorium_id);
      editTitle = p.title;
      editDesc = p.description || '';
      const map = {};
      for (const a of p.amenities || []) {
        map[a.id] = a.details || '';
      }
      editAmenities = map;
    }
  }

  function toggleEditAmenity(id) {
    if (editAmenities[id] !== undefined) {
      const copy = { ...editAmenities };
      delete copy[id];
      editAmenities = copy;
    } else {
      editAmenities = { ...editAmenities, [id]: '' };
    }
  }

  async function createUser(e) {
    e.preventDefault();
    msg = '';
    err = '';
    try {
      await api.adminCreateUser({
        full_name: uName,
        phone: uPhone,
        password: uPass,
        role: uRole,
        age: Number(uAge)
      });
      msg = "Foydalanuvchi ro'yxatga olindi!";
      uName = '';
      uPhone = '';
      await loadUsers();
    } catch (e2) {
      err = e2.message;
    }
  }

  async function updatePrice(e) {
    e.preventDefault();
    msg = '';
    err = '';
    try {
      await api.adminUpdatePricing(Number(pricePropId), Number(newPrice));
      msg = 'Narx muvaffaqiyatli belgilandi!';
      await onRefresh();
    } catch (e2) {
      err = e2.message;
    }
  }

  async function updateLocation(e) {
    e.preventDefault();
    msg = '';
    err = '';
    try {
      await api.adminUpdateLocation(Number(locPropId), {
        exact_address: locAddr,
        location_notes: locNotes,
        latitude: Number(locLat),
        longitude: Number(locLng),
        distance_meters: Number(locDist)
      });
      msg = 'Aniq lokatsiya va tushuntirish yangilandi!';
      await onRefresh();
    } catch (e2) {
      err = e2.message;
    }
  }

  async function assignBooking(e) {
    e.preventDefault();
    msg = '';
    err = '';
    try {
      await api.createBooking({
        property_id: Number(bookPropId),
        room_id: bookRoomId ? Number(bookRoomId) : null,
        guest_id: Number(bookGuestId),
        start_date: bookStart,
        end_date: bookEnd,
        admin_note: bookNote
      });
      msg = 'Kunlar belgilandi va uy egasi bilan aloqa uchun qayd saqlandi!';
      bookNote = '';
    } catch (e2) {
      err = e2.message;
    }
  }

  async function createSanatorium(e) {
    e.preventDefault();
    msg = '';
    err = '';
    try {
      await api.createSanatorium({
        name: sanName,
        region: sanRegion,
        address: sanAddr,
        latitude: Number(sanLat),
        longitude: Number(sanLng)
      });
      msg = "Yangi sanatoriya qo'shildi!";
      sanName = '';
      sanRegion = '';
      sanAddr = '';
      await onRefresh();
    } catch (e2) {
      err = e2.message;
    }
  }

  async function updatePropertyInfo(e) {
    e.preventDefault();
    msg = '';
    err = '';
    const existing = properties.find((x) => String(x.id) === String(editPropId));
    if (!existing) return;
    try {
      const amenityList = Object.entries(editAmenities).map(([id, details]) => ({
        amenity_id: Number(id),
        details
      }));
      await api.updateProperty(Number(editPropId), {
        sanatorium_id: Number(editSanId),
        title: editTitle,
        description: editDesc,
        exact_address: existing.exact_address,
        location_notes: existing.location_notes,
        latitude: existing.latitude,
        longitude: existing.longitude,
        distance_meters: existing.distance_meters,
        price_per_day: existing.price_per_day,
        amenities: amenityList
      });
      msg = "Xonadon ma'lumotlari va sharoitlari yangilandi!";
      await onRefresh();
    } catch (e2) {
      err = e2.message;
    }
  }
</script>

<section class="stack">
  <h2>Admin boshqaruv paneli</h2>

  {#if msg}<div class="alert">{msg}</div>{/if}
  {#if err}<div class="alert alert-error">{err}</div>{/if}

  <div class="grid-2">
    <!-- 1. Foydalanuvchilarni ro'yxatga olish -->
    <form class="card stack" onsubmit={createUser}>
      <h3>1. Foydalanuvchilarni ro'yxatga olish</h3>
      <div>
        <label for="au-name">Ism-familiya</label>
        <input id="au-name" bind:value={uName} required />
      </div>
      <div>
        <label for="au-phone">Telefon</label>
        <input id="au-phone" bind:value={uPhone} required placeholder="+99890..." />
      </div>
      <div class="grid-2">
        <div>
          <label for="au-role">Roli</label>
          <select id="au-role" bind:value={uRole}>
            <option value="guest">Ijaraga oluvchi</option>
            <option value="host">Ijaraga beruvchi</option>
            <option value="admin">Admin</option>
          </select>
        </div>
        <div>
          <label for="au-age">Yoshi</label>
          <input id="au-age" type="number" min="1" max="119" bind:value={uAge} required />
        </div>
      </div>
      <div>
        <label for="au-pass">Parol</label>
        <input id="au-pass" bind:value={uPass} required />
      </div>
      <button class="btn" type="submit">Ro'yxatga olish</button>
    </form>

    <!-- 2. Narxlarni belgilash -->
    <form class="card stack" onsubmit={updatePrice}>
      <h3>2. Narxlarni belgilash / yangilash</h3>
      <div>
        <label for="ap-prop">Xonadon</label>
        <select
          id="ap-prop"
          bind:value={pricePropId}
          onchange={(e) => {
            const p = properties.find((x) => String(x.id) === e.currentTarget.value);
            if (p) newPrice = p.price_per_day;
          }}
        >
          {#each properties as p}
            <option value={String(p.id)}>{p.title} ({formatSom(p.price_per_day)})</option>
          {/each}
        </select>
      </div>
      <div>
        <label for="ap-val">Yangi kunlik narx (so'm)</label>
        <input id="ap-val" type="number" min="1000" bind:value={newPrice} required />
      </div>
      <button class="btn btn-secondary" type="submit">Narxni saqlash</button>
    </form>

    <!-- 3. Aniq lokatsiyani tushuntirish -->
    <form class="card stack" onsubmit={updateLocation}>
      <h3>3. Aniq lokatsiyani kiritish va tushuntirish</h3>
      <div>
        <label for="al-prop">Xonadon</label>
        <select
          id="al-prop"
          bind:value={locPropId}
          onchange={(e) => syncLocFields(e.currentTarget.value)}
        >
          {#each properties as p}
            <option value={String(p.id)}>{p.title}</option>
          {/each}
        </select>
      </div>
      <div>
        <label for="al-addr">Aniq manzil</label>
        <input id="al-addr" bind:value={locAddr} required />
      </div>
      <div>
        <label for="al-notes">Aniq lokatsiya tushuntirishi (mo'ljal)</label>
        <textarea id="al-notes" bind:value={locNotes}></textarea>
      </div>
      <div class="grid-2">
        <div>
          <label for="al-lat">Latitude</label>
          <input id="al-lat" type="number" step="0.0001" bind:value={locLat} />
        </div>
        <div>
          <label for="al-lng">Longitude</label>
          <input id="al-lng" type="number" step="0.0001" bind:value={locLng} />
        </div>
      </div>
      <div>
        <label for="al-dist">Sanatoriyagacha masofa (metr)</label>
        <input id="al-dist" type="number" bind:value={locDist} />
      </div>
      <button class="btn" type="submit">Lokatsiyani yangilash</button>
    </form>

    <!-- 4. Kunlar belgilash va uy egasi bilan aloqani ta'minlash -->
    <form class="card stack" onsubmit={assignBooking}>
      <h3>4. Kunlar belgilash va mijozni bog'lash</h3>
      <div>
        <label for="ab-prop">Xonadon</label>
        <select
          id="ab-prop"
          bind:value={bookPropId}
          onchange={() => (bookRoomId = '')}
        >
          {#each properties as p}
            <option value={String(p.id)}>{p.title}</option>
          {/each}
        </select>
      </div>
      {#if selectedBookProp?.rooms?.length}
        <div>
          <label for="ab-room">Xona (ixtiyoriy)</label>
          <select id="ab-room" bind:value={bookRoomId}>
            <option value="">Butun xonadon</option>
            {#each selectedBookProp.rooms as rm}
              <option value={String(rm.id)}>{rm.name} ({formatSom(rm.price_per_day)}/kun)</option>
            {/each}
          </select>
        </div>
      {/if}
      <div>
        <label for="ab-guest">Ijaraga oluvchi (Mijoz)</label>
        <select id="ab-guest" bind:value={bookGuestId}>
          {#each users.filter((u) => u.role === 'guest') as g}
            <option value={String(g.id)}>{g.full_name} ({g.phone})</option>
          {/each}
        </select>
      </div>
      <div class="grid-2">
        <div>
          <label for="ab-s">Kelish kuni</label>
          <input id="ab-s" type="date" bind:value={bookStart} required />
        </div>
        <div>
          <label for="ab-e">Ketish kuni</label>
          <input id="ab-e" type="date" bind:value={bookEnd} required />
        </div>
      </div>
      <div>
        <label for="ab-note">Xonadon egasi va mijoz aloqasi haqida izoh</label>
        <textarea id="ab-note" bind:value={bookNote} placeholder="Masalan: Uy egasiga xabar berildi..."></textarea>
      </div>
      <button class="btn btn-secondary" type="submit">Kun belgilash va tasdiqlash</button>
    </form>

    <!-- 5. Yangi sanatoriya qo'shish -->
    <form class="card stack" onsubmit={createSanatorium}>
      <h3>5. Yangi sanatoriya qo'shish</h3>
      <div>
        <label for="as-name">Sanatoriya nomi</label>
        <input id="as-name" bind:value={sanName} required placeholder="Masalan: Oqtosh Sanatoriyasi" />
      </div>
      <div>
        <label for="as-region">Viloyat / Hudud</label>
        <input id="as-region" bind:value={sanRegion} required placeholder="Masalan: Toshkent viloyati" />
      </div>
      <div>
        <label for="as-addr">Manzil</label>
        <input id="as-addr" bind:value={sanAddr} required placeholder="Tuman va ko'cha nomi" />
      </div>
      <div class="grid-2">
        <div>
          <label for="as-lat">Latitude</label>
          <input id="as-lat" type="number" step="0.0001" bind:value={sanLat} />
        </div>
        <div>
          <label for="as-lng">Longitude</label>
          <input id="as-lng" type="number" step="0.0001" bind:value={sanLng} />
        </div>
      </div>
      <button class="btn" type="submit">Sanatoriya qo'shish</button>
    </form>

    <!-- 6. Xonadon ma'lumotlari va sharoitlarini tahrirlash -->
    <form class="card stack" onsubmit={updatePropertyInfo}>
      <h3>6. Xonadon va sharoitlarni tushuntirish / tahrirlash</h3>
      <div>
        <label for="ae-prop">Xonadon</label>
        <select
          id="ae-prop"
          bind:value={editPropId}
          onchange={(e) => syncEditFields(e.currentTarget.value)}
        >
          {#each properties as p}
            <option value={String(p.id)}>{p.title}</option>
          {/each}
        </select>
      </div>
      <div>
        <label for="ae-san">Sanatoriya</label>
        <select id="ae-san" bind:value={editSanId}>
          {#each sanatoriums as s}
            <option value={String(s.id)}>{s.name}</option>
          {/each}
        </select>
      </div>
      <div>
        <label for="ae-title">Sarlavha</label>
        <input id="ae-title" bind:value={editTitle} required />
      </div>
      <div>
        <label for="ae-desc">Xonadon haqida ma'lumot</label>
        <textarea id="ae-desc" bind:value={editDesc}></textarea>
      </div>
      <div class="stack">
        <strong>Sharoitlar va tushuntirishlar:</strong>
        {#each amenities as a}
          <div class="row">
            <button
              type="button"
              class={editAmenities[a.id] !== undefined ? 'btn' : 'btn btn-outline'}
              onclick={() => toggleEditAmenity(a.id)}
            >
              {a.name}
            </button>
            {#if editAmenities[a.id] !== undefined}
              <input
                style="flex: 1;"
                placeholder="Sharoit tafsiloti..."
                value={editAmenities[a.id]}
                oninput={(e) => (editAmenities = { ...editAmenities, [a.id]: e.currentTarget.value })}
              />
            {/if}
          </div>
        {/each}
      </div>
      <button class="btn btn-secondary" type="submit">Ma'lumot va sharoitlarni saqlash</button>
    </form>
  </div>

  <div class="card stack">
    <h3>Ro'yxatdagi foydalanuvchilar ({users.length})</h3>
    <div style="overflow-x: auto;">
      <table style="width: 100%; border-collapse: collapse;">
        <thead>
          <tr>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid var(--border-color);">Ism</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid var(--border-color);">Telefon</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid var(--border-color);">Rol</th>
            <th style="text-align: left; padding: 0.5rem; border-bottom: 2px solid var(--border-color);">Yosh</th>
          </tr>
        </thead>
        <tbody>
          {#each users as u}
            <tr>
              <td style="padding: 0.5rem; border-bottom: 1px solid var(--border-color);">{u.full_name}</td>
              <td style="padding: 0.5rem; border-bottom: 1px solid var(--border-color);">{u.phone}</td>
              <td style="padding: 0.5rem; border-bottom: 1px solid var(--border-color);"><span class="badge">{u.role}</span></td>
              <td style="padding: 0.5rem; border-bottom: 1px solid var(--border-color);">{u.age}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </div>
</section>
