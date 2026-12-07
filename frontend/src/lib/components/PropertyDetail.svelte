<script>
  import { api, formatSom } from '../api.js';

  let { propertyId, user = null, onBack, onRequireAuth, onBookingCreated } = $props();

  let property = $state(null);
  let availability = $state([]);
  let loading = $state(true);
  let error = $state('');

  let selectedRoomId = $state('');
  let startDate = $state('');
  let endDate = $state('');
  let bookingMsg = $state('');
  let bookingErr = $state('');
  let submitting = $state(false);

  async function load() {
    loading = true;
    error = '';
    try {
      const [p, avail] = await Promise.all([
        api.getProperty(propertyId),
        api.getAvailability(propertyId)
      ]);
      property = p;
      availability = avail;
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    if (propertyId) {
      load();
    }
  });

  async function submitBooking(e) {
    e.preventDefault();
    if (!user) {
      onRequireAuth();
      return;
    }
    submitting = true;
    bookingErr = '';
    bookingMsg = '';
    try {
      const payload = {
        property_id: property.id,
        room_id: selectedRoomId ? Number(selectedRoomId) : null,
        start_date: startDate,
        end_date: endDate
      };
      await api.createBooking(payload);
      bookingMsg = 'Kunlar muvaffaqiyatli belgilandi! Tez orada admin xonadon egasi bilan bog\'lab beradi.';
      availability = await api.getAvailability(property.id);
      if (onBookingCreated) onBookingCreated();
    } catch (err) {
      bookingErr = err.message;
    } finally {
      submitting = false;
    }
  }
</script>

<section class="stack">
  <div>
    <button class="btn btn-outline" onclick={onBack}>← Barcha uylarga qaytish</button>
  </div>

  {#if loading}
    <div class="card">Yuklanmoqda...</div>
  {:else if error}
    <div class="alert alert-error">{error}</div>
  {:else if property}
    <div class="card stack">
      <div class="row" style="justify-content: space-between;">
        <span class="badge">{property.sanatorium_name} ({property.distance_meters} metr)</span>
        <span class="price-tag">{formatSom(property.price_per_day)} / kun</span>
      </div>

      <h1>{property.title}</h1>
      <p>{property.description}</p>

      <div class="card" style="background: var(--bg-highlight);">
        <h3>Aniq lokatsiya va mo'ljal</h3>
        <p><strong>Manzil:</strong> {property.exact_address}</p>
        {#if property.location_notes}
          <p><strong>Admin tushuntirishi:</strong> {property.location_notes}</p>
        {/if}
        <p>
          <strong>Koordinatalar:</strong> {property.latitude}, {property.longitude}
        </p>
        <a
          class="btn btn-outline"
          target="_blank"
          rel="noreferrer"
          href={`https://www.openstreetmap.org/?mlat=${property.latitude}&mlon=${property.longitude}#map=17/${property.latitude}/${property.longitude}`}
        >
          Xaritada aniq nuqtani ko'rish ↗
        </a>
      </div>

      <div class="stack">
        <h3>Sharoitlar va tushuntirishlar</h3>
        {#if property.amenities?.length}
          <div class="grid-2">
            {#each property.amenities as a}
              <div class="card" style="background: var(--bg-page);">
                <strong>{a.name}</strong>
                {#if a.details}
                  <p style="margin-top: 0.3rem; margin-bottom: 0;">{a.details}</p>
                {/if}
              </div>
            {/each}
          </div>
        {:else}
          <p>Sharoitlar haqida ma'lumot kiritilmagan.</p>
        {/if}
      </div>

      {#if property.rooms?.length}
        <div class="stack">
          <h3>Mavjud xonalar</h3>
          <div class="grid-2">
            {#each property.rooms as r}
              <div class="card" style="background: var(--bg-page);">
                <div class="row" style="justify-content: space-between;">
                  <strong>{r.name}</strong>
                  <span class="badge">{r.capacity} kishilik</span>
                </div>
                <div class="price-tag" style="margin: 0.4rem 0;">{formatSom(r.price_per_day)} / kun</div>
                <p style="margin: 0;">{r.description}</p>
              </div>
            {/each}
          </div>
        </div>
      {/if}

      <div class="card" style="background: var(--bg-page);">
        <h3>Uy egasi va aloqa</h3>
        <p><strong>Ijaraga beruvchi:</strong> {property.host_name}</p>
        <p style="margin-bottom: 0;"><strong>Telefon:</strong> {property.host_phone}</p>
      </div>
    </div>

    <div class="grid-2">
      <div class="card stack">
        <h3>Band qilingan kunlar</h3>
        {#if availability.length === 0}
          <p>Hozircha barcha kunlar bo'sh.</p>
        {:else}
          <ul class="avail-list">
            {#each availability as av}
              <li>
                <strong>{av.start_date}</strong> — <strong>{av.end_date}</strong>
                <span class="badge">{av.status === 'confirmed' ? 'Tasdiqlangan' : 'Kutilmoqda'}</span>
              </li>
            {/each}
          </ul>
        {/if}
      </div>

      <div class="card stack">
        <h3>Kunlarni belgilash</h3>
        {#if bookingErr}
          <div class="alert alert-error">{bookingErr}</div>
        {/if}
        {#if bookingMsg}
          <div class="alert">{bookingMsg}</div>
        {/if}

        <form class="stack" onsubmit={submitBooking}>
          {#if property.rooms?.length}
            <div>
              <label for="book-room">Xonani tanlang (ixtiyoriy)</label>
              <select id="book-room" bind:value={selectedRoomId}>
                <option value="">Butun xonadon ({formatSom(property.price_per_day)}/kun)</option>
                {#each property.rooms as r}
                  <option value={String(r.id)}>{r.name} ({formatSom(r.price_per_day)}/kun)</option>
                {/each}
              </select>
            </div>
          {/if}

          <div class="grid-2">
            <div>
              <label for="start-d">Kelish kuni</label>
              <input id="start-d" type="date" bind:value={startDate} required />
            </div>
            <div>
              <label for="end-d">Ketish kuni</label>
              <input id="end-d" type="date" bind:value={endDate} required />
            </div>
          </div>

          <button class="btn" type="submit" disabled={submitting}>
            {user ? (submitting ? 'Saqlanmoqda...' : 'Kunlarni belgilash') : 'Kirish va kun belgilash'}
          </button>
        </form>
      </div>
    </div>
  {/if}
</section>

<style>
  .avail-list {
    margin: 0;
    padding-left: 1.2rem;
    display: flex;
    flex-direction: column;
    gap: 0.6rem;
  }
</style>
