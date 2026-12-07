<script>
  import { api } from '../api.js';

  let { user } = $props();

  let bookings = $state([]);
  let loading = $state(true);
  let error = $state('');
  let msg = $state('');

  let editId = $state(null);
  let editStart = $state('');
  let editEnd = $state('');

  let connectId = $state(null);
  let connectStatus = $state('confirmed');
  let connectNote = $state('');

  async function load() {
    loading = true;
    error = '';
    try {
      bookings = await api.myBookings();
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    if (user) load();
  });

  function startEdit(b) {
    editId = b.id;
    editStart = b.start_date;
    editEnd = b.end_date;
    msg = '';
    error = '';
  }

  async function saveDates(e) {
    e.preventDefault();
    try {
      await api.updateBookingDates(editId, { start_date: editStart, end_date: editEnd });
      msg = 'Kunlar muvaffaqiyatli o\'zgartirildi!';
      editId = null;
      await load();
    } catch (err) {
      error = err.message;
    }
  }

  function startConnect(b) {
    connectId = b.id;
    connectStatus = b.status || 'confirmed';
    connectNote = b.admin_note || '';
    msg = '';
    error = '';
  }

  async function saveConnect(e) {
    e.preventDefault();
    try {
      await api.adminConnectBooking(connectId, { status: connectStatus, admin_note: connectNote });
      msg = 'Xonadon egasi va mijoz aloqasi yangilandi!';
      connectId = null;
      await load();
    } catch (err) {
      error = err.message;
    }
  }

  async function cancelBooking(b) {
    msg = '';
    error = '';
    try {
      await api.cancelBooking(b.id);
      msg = 'Band qilish bekor qilindi.';
      if (editId === b.id) editId = null;
      await load();
    } catch (err) {
      error = err.message;
    }
  }
</script>

<section class="stack">
  <h2>Belgilangan kunlar va bandlovlar</h2>

  {#if msg}
    <div class="alert">{msg}</div>
  {/if}
  {#if error}
    <div class="alert alert-error">{error}</div>
  {/if}

  {#if loading}
    <div class="card">Yuklanmoqda...</div>
  {:else if bookings.length === 0}
    <div class="card">Hozircha bandlovlar mavjud emas.</div>
  {:else}
    <div class="stack">
      {#each bookings as b}
        <article class="card stack">
          <div class="row" style="justify-content: space-between;">
            <h3>{b.property_title} {b.room_name ? `— ${b.room_name}` : ''}</h3>
            <span class="badge">
              {b.status === 'confirmed'
                ? 'Tasdiqlangan'
                : b.status === 'cancelled'
                  ? 'Bekor qilingan'
                  : b.status === 'completed'
                    ? 'Yakunlangan'
                    : 'Kutilmoqda'}
            </span>
          </div>

          <p>
            <strong>Kunlar:</strong> {b.start_date} dan {b.end_date} gacha
          </p>
          <p>
            <strong>Ijaraga oluvchi:</strong> {b.guest_name} ({b.guest_phone})
          </p>
          <p>
            <strong>Xonadon egasi:</strong> {b.host_name} ({b.host_phone})
          </p>
          {#if b.admin_note}
            <div class="alert" style="margin-bottom: 0;">
              <strong>Admin izohi:</strong> {b.admin_note}
            </div>
          {/if}

          <div class="row">
            {#if (user.role === 'guest' || user.role === 'admin') && (b.status === 'pending' || b.status === 'confirmed')}
              <button class="btn btn-outline" onclick={() => startEdit(b)}>
                Kunini o'zgartirish
              </button>
              <button class="btn btn-danger" onclick={() => cancelBooking(b)}>
                Bandlovni bekor qilish
              </button>
            {/if}

            {#if user.role === 'admin'}
              <button class="btn btn-secondary" onclick={() => startConnect(b)}>
                Aloqani tasdiqlash / Izoh
              </button>
            {/if}
          </div>

          {#if editId === b.id}
            <form class="card stack" style="background: var(--bg-page);" onsubmit={saveDates}>
              <h4>Yangi kunlarni tanlang</h4>
              <div class="grid-2">
                <div>
                  <label for={`es-${b.id}`}>Yangi kelish kuni</label>
                  <input id={`es-${b.id}`} type="date" bind:value={editStart} required />
                </div>
                <div>
                  <label for={`ee-${b.id}`}>Yangi ketish kuni</label>
                  <input id={`ee-${b.id}`} type="date" bind:value={editEnd} required />
                </div>
              </div>
              <div class="row">
                <button class="btn" type="submit">Saqlash</button>
                <button class="btn btn-outline" type="button" onclick={() => (editId = null)}>Bekor qilish</button>
              </div>
            </form>
          {/if}

          {#if connectId === b.id}
            <form class="card stack" style="background: var(--bg-page);" onsubmit={saveConnect}>
              <h4>Uy egasi bilan foydalanuvchi aloqasini tasdiqlash</h4>
              <div>
                <label for={`cs-${b.id}`}>Holati</label>
                <select id={`cs-${b.id}`} bind:value={connectStatus}>
                  <option value="pending">Kutilmoqda</option>
                  <option value="confirmed">Tasdiqlangan</option>
                  <option value="completed">Yakunlangan</option>
                  <option value="cancelled">Bekor qilingan</option>
                </select>
              </div>
              <div>
                <label for={`cn-${b.id}`}>Admin izohi (aloqa va uchrashuv bo'yicha)</label>
                <textarea id={`cn-${b.id}`} bind:value={connectNote} placeholder="Masalan: Uy egasi bilan gaplashildi..."></textarea>
              </div>
              <div class="row">
                <button class="btn" type="submit">Saqlash</button>
                <button class="btn btn-outline" type="button" onclick={() => (connectId = null)}>Yopish</button>
              </div>
            </form>
          {/if}
        </article>
      {/each}
    </div>
  {/if}
</section>
