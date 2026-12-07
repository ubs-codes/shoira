<script>
  import { formatSom } from '../api.js';

  let {
    properties = [],
    sanatoriums = [],
    amenities = [],
    selectedSanatoriumId = '',
    selectedAmenityIds = [],
    minPrice = '',
    maxPrice = '',
    sortBy = 'price_asc',
    compareIds = [],
    loading = false,
    onFilterChange,
    onToggleCompare,
    onSelectProperty,
    onOpenCompare
  } = $props();

  let minInput = $state('');
  let maxInput = $state('');

  $effect(() => {
    minInput = minPrice;
    maxInput = maxPrice;
  });

  function applyFilters(overrides = {}) {
    onFilterChange({
      sanatoriumId: selectedSanatoriumId,
      amenityIds: selectedAmenityIds,
      min: minInput,
      max: maxInput,
      sort: sortBy,
      ...overrides
    });
  }

  function toggleAmenity(id) {
    const exists = selectedAmenityIds.includes(id);
    const next = exists
      ? selectedAmenityIds.filter((x) => x !== id)
      : [...selectedAmenityIds, id];
    applyFilters({ amenityIds: next });
  }

  function resetFilters() {
    minInput = '';
    maxInput = '';
    onFilterChange({
      sanatoriumId: '',
      amenityIds: [],
      min: '',
      max: '',
      sort: 'price_asc'
    });
  }

  let hasFilters = $derived(
    Boolean(selectedSanatoriumId || selectedAmenityIds.length || minPrice || maxPrice || sortBy !== 'price_asc')
  );
</script>

<section class="stack">
  <div class="card stack">
    <div class="row" style="justify-content: space-between;">
      <h2 style="margin: 0;">Sanatoriya atrofidagi uylarni qidirish</h2>
      {#if hasFilters}
        <button type="button" class="btn btn-outline" onclick={resetFilters}>Filtrlarni tozalash</button>
      {/if}
    </div>
    <div class="grid-2">
      <div>
        <label for="san-filter">Sanatoriya</label>
        <select
          id="san-filter"
          value={selectedSanatoriumId}
          onchange={(e) => applyFilters({ sanatoriumId: e.currentTarget.value })}
        >
          <option value="">Barcha sanatoriyalar</option>
          {#each sanatoriums as s}
            <option value={String(s.id)}>{s.name} ({s.region})</option>
          {/each}
        </select>
      </div>

      <div>
        <label for="sort-filter">Saralash (Narx va masofa)</label>
        <select
          id="sort-filter"
          value={sortBy}
          onchange={(e) => applyFilters({ sort: e.currentTarget.value })}
        >
          <option value="price_asc">Avval arzon narxlar</option>
          <option value="price_desc">Avval qimmat narxlar</option>
          <option value="distance_asc">Sanatoriyaga eng yaqin</option>
        </select>
      </div>
    </div>

    <div class="grid-2">
      <div>
        <label for="min-price">Eng kam narx (so'm / kun)</label>
        <input
          id="min-price"
          type="number"
          min="0"
          step="10000"
          placeholder="Masalan: 100000"
          bind:value={minInput}
          onchange={() => applyFilters()}
        />
      </div>
      <div>
        <label for="max-price">Eng ko'p narx (so'm / kun)</label>
        <input
          id="max-price"
          type="number"
          min="0"
          step="10000"
          placeholder="Masalan: 200000"
          bind:value={maxInput}
          onchange={() => applyFilters()}
        />
      </div>
    </div>

    <div>
      <span style="font-weight: 700; display: block; margin-bottom: 0.4rem;">Sharoitlar bo'yicha saralash:</span>
      <div class="row">
        {#each amenities as a}
          <button
            type="button"
            class={selectedAmenityIds.includes(a.id) ? 'btn' : 'btn btn-outline'}
            onclick={() => toggleAmenity(a.id)}
          >
            {a.name}
          </button>
        {/each}
      </div>
    </div>
  </div>

  {#if compareIds.length > 0}
    <div class="alert row" style="justify-content: space-between;">
      <span>Solishtirish uchun {compareIds.length} ta uy tanlandi (ko'pi bilan 3 ta)</span>
      <button class="btn btn-secondary" onclick={onOpenCompare}>Narx va sharoitlarni solishtirish</button>
    </div>
  {/if}

  {#if loading}
    <div class="card">Ma'lumotlar yuklanmoqda...</div>
  {:else if properties.length === 0}
    <div class="card">Tanlangan mezonlar bo'yicha mehmon uylari topilmadi.</div>
  {:else}
    <div class="grid-2">
      {#each properties as p}
        <article class="card stack prop-card">
          <div class="row" style="justify-content: space-between;">
            <span class="badge">{p.sanatorium_name}</span>
            <span class="badge">{p.distance_meters} metr</span>
          </div>

          <h3>{p.title}</h3>
          <div class="price-tag">{formatSom(p.price_per_day)} / kun</div>

          <p><strong>Aniq manzil:</strong> {p.exact_address}</p>
          <p>{p.description}</p>

          {#if p.amenities?.length}
            <div class="row">
              {#each p.amenities.slice(0, 4) as a}
                <span class="badge">{a.name}</span>
              {/each}
            </div>
          {/if}

          <div class="row" style="margin-top: auto; justify-content: space-between;">
            <button class="btn" onclick={() => onSelectProperty(p.id)}>
              Batafsil va kun belgilash
            </button>
            <button
              type="button"
              class={compareIds.includes(p.id) ? 'btn btn-secondary' : 'btn btn-outline'}
              onclick={() => onToggleCompare(p.id)}
            >
              {compareIds.includes(p.id) ? 'Tanlandi ✓' : '+ Solishtirish'}
            </button>
          </div>
        </article>
      {/each}
    </div>
  {/if}
</section>
