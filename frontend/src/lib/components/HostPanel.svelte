<script>
  import { api, formatSom } from '../api.js';

  let { user, sanatoriums = [], amenities = [], properties = [], onRefresh } = $props();

  let editingPropId = $state(null);
  let title = $state('');
  let sanatoriumId = $state('');
  let description = $state('');
  let exactAddress = $state('');
  let locationNotes = $state('');
  let latitude = $state(41.07);
  let longitude = $state(71.82);
  let distanceMeters = $state(250);
  let pricePerDay = $state(120000);
  let selectedAmenities = $state({});

  let roomPropId = $state('');
  let roomName = $state('');
  let roomCapacity = $state(2);
  let roomPrice = $state(120000);
  let roomDesc = $state('');

  let msg = $state('');
  let err = $state('');

  let myProperties = $derived(properties.filter((p) => p.host_id === user?.id));

  $effect(() => {
    if (!sanatoriumId && sanatoriums.length > 0) {
      sanatoriumId = String(sanatoriums[0].id);
    }
    if (!roomPropId && myProperties.length > 0) {
      roomPropId = String(myProperties[0].id);
    }
  });

  function toggleAmenity(id) {
    if (selectedAmenities[id] !== undefined) {
      const copy = { ...selectedAmenities };
      delete copy[id];
      selectedAmenities = copy;
    } else {
      selectedAmenities = { ...selectedAmenities, [id]: '' };
    }
  }

  function resetPropertyForm() {
    editingPropId = null;
    title = '';
    description = '';
    exactAddress = '';
    locationNotes = '';
    latitude = 41.07;
    longitude = 71.82;
    distanceMeters = 250;
    pricePerDay = 120000;
    selectedAmenities = {};
    if (sanatoriums.length > 0) {
      sanatoriumId = String(sanatoriums[0].id);
    }
  }

  function startEditProperty(p) {
    editingPropId = p.id;
    sanatoriumId = String(p.sanatorium_id);
    title = p.title;
    description = p.description || '';
    exactAddress = p.exact_address || '';
    locationNotes = p.location_notes || '';
    latitude = p.latitude ?? 41.07;
    longitude = p.longitude ?? 71.82;
    distanceMeters = p.distance_meters ?? 250;
    pricePerDay = p.price_per_day ?? 120000;
    const map = {};
    for (const a of p.amenities || []) {
      map[a.id] = a.details || '';
    }
    selectedAmenities = map;
    msg = '';
    err = '';
  }

  async function saveProperty(e) {
    e.preventDefault();
    msg = '';
    err = '';
    try {
      const amenityList = Object.entries(selectedAmenities).map(([id, details]) => ({
        amenity_id: Number(id),
        details
      }));
      const payload = {
        sanatorium_id: Number(sanatoriumId),
        title,
        description,
        exact_address: exactAddress,
        location_notes: locationNotes,
        latitude: Number(latitude),
        longitude: Number(longitude),
        distance_meters: Number(distanceMeters),
        price_per_day: Number(pricePerDay),
        amenities: amenityList
      };
      if (editingPropId) {
        await api.updateProperty(editingPropId, payload);
        msg = "Xonadon ma'lumotlari yangilandi!";
      } else {
        await api.createProperty(payload);
        msg = "Xonadon muvaffaqiyatli qo'shildi!";
      }
      resetPropertyForm();
      await onRefresh();
    } catch (e2) {
      err = e2.message;
    }
  }

  async function addRoom(e) {
    e.preventDefault();
    msg = '';
    err = '';
    try {
      await api.addRoom(Number(roomPropId), {
        name: roomName,
        capacity: Number(roomCapacity),
        price_per_day: Number(roomPrice),
        description: roomDesc
      });
      msg = "Yangi xona haqida ma'lumot saqlandi!";
      roomName = '';
      roomDesc = '';
      await onRefresh();
    } catch (e2) {
      err = e2.message;
    }
  }
</script>

<section class="stack">
  <h2>Ijaraga beruvchi kabineti — Xona va xonadon ma'lumotlari</h2>

  {#if msg}<div class="alert">{msg}</div>{/if}
  {#if err}<div class="alert alert-error">{err}</div>{/if}

  <div class="grid-2">
    <form class="card stack" onsubmit={saveProperty}>
      <h3>{editingPropId ? "Xonadon ma'lumotlarini tahrirlash" : "Yangi xonadon haqida ma'lumot berish"}</h3>
      <div>
        <label for="h-san">Yaqin sanatoriya</label>
        <select id="h-san" bind:value={sanatoriumId}>
          {#each sanatoriums as s}
            <option value={String(s.id)}>{s.name}</option>
          {/each}
        </select>
      </div>
      <div>
        <label for="h-title">Xonadon nomi</label>
        <input id="h-title" bind:value={title} required placeholder="Masalan: Fayzli Mehmon Uyi" />
      </div>
      <div>
        <label for="h-addr">Aniq manzil</label>
        <input id="h-addr" bind:value={exactAddress} required placeholder="Ko'cha va uy raqami" />
      </div>
      <div>
        <label for="h-notes">Mo'ljal / Lokatsiyani tushuntirish</label>
        <textarea id="h-notes" bind:value={locationNotes} placeholder="Sanatoriya darvozasidan necha metr..."></textarea>
      </div>
      <div class="grid-2">
        <div>
          <label for="h-dist">Masofa (metr)</label>
          <input id="h-dist" type="number" bind:value={distanceMeters} />
        </div>
        <div>
          <label for="h-price">Kunlik narx (so'm)</label>
          <input id="h-price" type="number" bind:value={pricePerDay} required />
        </div>
      </div>
      <div>
        <label for="h-desc">Xonadon tavsifi</label>
        <textarea id="h-desc" bind:value={description}></textarea>
      </div>
      <div class="stack">
        <strong>Sharoitlar:</strong>
        {#each amenities as a}
          <div class="row">
            <button
              type="button"
              class={selectedAmenities[a.id] !== undefined ? 'btn' : 'btn btn-outline'}
              onclick={() => toggleAmenity(a.id)}
            >
              {a.name}
            </button>
            {#if selectedAmenities[a.id] !== undefined}
              <input
                style="flex: 1;"
                placeholder="Sharoit tafsiloti..."
                value={selectedAmenities[a.id]}
                oninput={(e) => (selectedAmenities = { ...selectedAmenities, [a.id]: e.currentTarget.value })}
              />
            {/if}
          </div>
        {/each}
      </div>
      <div class="row">
        <button class="btn" type="submit">
          {editingPropId ? "O'zgarishlarni saqlash" : 'Xonadonni saqlash'}
        </button>
        {#if editingPropId}
          <button type="button" class="btn btn-outline" onclick={resetPropertyForm}>Bekor qilish</button>
        {/if}
      </div>
    </form>

    <div class="stack">
      <form class="card stack" onsubmit={addRoom}>
        <h3>Mavjud xonadonga xona qo'shish</h3>
        {#if myProperties.length === 0}
          <p>Avval chap tomondagi forma orqali xonadon qo'shing.</p>
        {:else}
          <div>
            <label for="r-prop">Xonadon</label>
            <select id="r-prop" bind:value={roomPropId}>
              {#each myProperties as p}
                <option value={String(p.id)}>{p.title}</option>
              {/each}
            </select>
          </div>
          <div>
            <label for="r-name">Xona nomi</label>
            <input id="r-name" bind:value={roomName} required placeholder="Masalan: 1-xona (2 kishilik)" />
          </div>
          <div class="grid-2">
            <div>
              <label for="r-cap">Sig'imi (kishi)</label>
              <input id="r-cap" type="number" min="1" bind:value={roomCapacity} required />
            </div>
            <div>
              <label for="r-price">Kunlik narxi (so'm)</label>
              <input id="r-price" type="number" min="1000" bind:value={roomPrice} required />
            </div>
          </div>
          <div>
            <label for="r-desc">Xona sharoiti haqida ma'lumot</label>
            <textarea id="r-desc" bind:value={roomDesc}></textarea>
          </div>
          <button class="btn btn-secondary" type="submit">Xona qo'shish</button>
        {/if}
      </form>

      <div class="card stack">
        <h3>Mening xonadonlarim ({myProperties.length})</h3>
        {#each myProperties as p}
          <div class="card stack" style="background: var(--bg-page);">
            <div class="row" style="justify-content: space-between;">
              <strong>{p.title}</strong>
              <span class="price-tag">{formatSom(p.price_per_day)}</span>
            </div>
            <p style="margin: 0;">Xonalar soni: {p.rooms?.length || 0}</p>
            {#if p.rooms?.length}
              <ul style="margin: 0; padding-left: 1.2rem;">
                {#each p.rooms as r}
                  <li>{r.name} — {formatSom(r.price_per_day)} ({r.capacity} kishi)</li>
                {/each}
              </ul>
            {/if}
            <div>
              <button type="button" class="btn btn-outline" onclick={() => startEditProperty(p)}>
                Tahrirlash
              </button>
            </div>
          </div>
        {/each}
      </div>
    </div>
  </div>
</section>
