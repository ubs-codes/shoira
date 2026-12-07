<script>
  let {
    user = null,
    activeTab = 'list',
    compareCount = 0,
    ageValue = 40,
    onNavigate,
    onAgeChange,
    onOpenAuth,
    onLogout
  } = $props();

  const roleLabels = {
    admin: 'Admin',
    host: 'Ijaraga beruvchi',
    guest: 'Ijaraga oluvchi'
  };
</script>

<header class="site-header">
  <div class="container header-inner">
    <div class="brand-block">
      <button class="brand-btn" onclick={() => onNavigate('list')}>
        Mehmon Uylari
      </button>
      <span class="subtitle">Sanatoriya putyovkasiga navbat kutmay davolanish</span>
    </div>

    <nav class="row" aria-label="Asosiy menyu">
      <button
        class={activeTab === 'list' ? 'btn' : 'btn btn-outline'}
        onclick={() => onNavigate('list')}
      >
        Uylar
      </button>

      <button
        class={activeTab === 'compare' ? 'btn' : 'btn btn-outline'}
        onclick={() => onNavigate('compare')}
      >
        Solishtirish ({compareCount})
      </button>

      {#if user}
        <button
          class={activeTab === 'bookings' ? 'btn' : 'btn btn-outline'}
          onclick={() => onNavigate('bookings')}
        >
          Kunlar / Bandlovlar
        </button>

        {#if user.role === 'host'}
          <button
            class={activeTab === 'host' ? 'btn' : 'btn btn-outline'}
            onclick={() => onNavigate('host')}
          >
            Xonadonim
          </button>
        {/if}

        {#if user.role === 'admin'}
          <button
            class={activeTab === 'admin' ? 'btn' : 'btn btn-outline'}
            onclick={() => onNavigate('admin')}
          >
            Admin Panel
          </button>
        {/if}
      {/if}
    </nav>

    <div class="row controls">
      <div class="age-box">
        <label for="age-select" class="age-label">Yoshga mos rang:</label>
        <select
          id="age-select"
          value={ageValue <= 35 ? '28' : ageValue <= 55 ? '45' : '65'}
          onchange={(e) => onAgeChange(Number(e.currentTarget.value))}
        >
          <option value="28">18–35 yosh</option>
          <option value="45">36–55 yosh</option>
          <option value="65">56+ yosh (Katta shrift)</option>
        </select>
      </div>

      {#if user}
        <div class="row">
          <span class="badge">{user.full_name} ({roleLabels[user.role] || user.role}, {user.age} yosh)</span>
          <button class="btn btn-outline" onclick={onLogout}>Chiqish</button>
        </div>
      {:else}
        <button class="btn btn-secondary" onclick={onOpenAuth}>Kirish / Ro'yxatdan o'tish</button>
      {/if}
    </div>
  </div>
</header>

<style>
  .site-header {
    background: var(--bg-card);
    border-bottom: 3px solid var(--border-color);
  }
  .header-inner {
    display: flex;
    flex-direction: column;
    gap: 0.9rem;
  }
  .brand-block {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0.75rem;
  }
  .brand-btn {
    background: none;
    border: none;
    padding: 0;
    font-size: 1.65rem;
    font-weight: 800;
    color: var(--accent-primary);
    cursor: pointer;
  }
  .subtitle {
    font-weight: 600;
    color: var(--text-muted);
  }
  .controls {
    justify-content: space-between;
  }
  .age-box {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .age-label {
    margin: 0;
    white-space: nowrap;
  }
  .age-box select {
    width: auto;
    min-width: 190px;
  }
</style>
