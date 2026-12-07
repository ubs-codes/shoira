<script>
  import { formatSom } from '../api.js';

  let { properties = [], allAmenities = [], onSelectProperty, onRemoveCompare, onBack } = $props();

  function hasAmenity(prop, amenityId) {
    return prop.amenities?.find((a) => a.id === amenityId) || null;
  }
</script>

<section class="stack">
  <div class="row" style="justify-content: space-between;">
    <h2>Narxlar va sharoitlarni solishtirish</h2>
    <button class="btn btn-outline" onclick={onBack}>← Ro'yxatga qaytish</button>
  </div>

  {#if properties.length === 0}
    <div class="card stack">
      <p>Solishtirish uchun uylar tanlanmagan. Ro'yxatdan kamida 2 ta uyni "+ Solishtirish" tugmasi bilan tanlang.</p>
      <div>
        <button class="btn" onclick={onBack}>Uylarni ko'rish</button>
      </div>
    </div>
  {:else}
    <div class="table-wrap card">
      <table>
        <thead>
          <tr>
            <th>Ko'rsatkich</th>
            {#each properties as p}
              <th>
                <div class="stack" style="gap: 0.4rem;">
                  <span>{p.title}</span>
                  <button class="btn btn-outline" onclick={() => onRemoveCompare(p.id)}>Olib tashlash</button>
                </div>
              </th>
            {/each}
          </tr>
        </thead>
        <tbody>
          <tr>
            <td><strong>Kunlik narx</strong></td>
            {#each properties as p}
              <td><span class="price-tag">{formatSom(p.price_per_day)}</span></td>
            {/each}
          </tr>
          <tr>
            <td><strong>Sanatoriya</strong></td>
            {#each properties as p}
              <td>{p.sanatorium_name}</td>
            {/each}
          </tr>
          <tr>
            <td><strong>Masofa</strong></td>
            {#each properties as p}
              <td><strong>{p.distance_meters} metr</strong></td>
            {/each}
          </tr>
          <tr>
            <td><strong>Aniq lokatsiya</strong></td>
            {#each properties as p}
              <td>{p.exact_address}</td>
            {/each}
          </tr>
          <tr>
            <td><strong>Xonalar soni</strong></td>
            {#each properties as p}
              <td>{p.rooms?.length || 0} ta xona</td>
            {/each}
          </tr>
          {#each allAmenities as a}
            <tr>
              <td><strong>{a.name}</strong></td>
              {#each properties as p}
                {@const match = hasAmenity(p, a.id)}
                <td>
                  {#if match}
                    <span class="badge">Bor ✓</span>
                    {#if match.details}
                      <div style="font-size: 0.9rem; margin-top: 0.25rem;">{match.details}</div>
                    {/if}
                  {:else}
                    <span>—</span>
                  {/if}
                </td>
              {/each}
            </tr>
          {/each}
          <tr>
            <td><strong>Harakat</strong></td>
            {#each properties as p}
              <td>
                <button class="btn" onclick={() => onSelectProperty(p.id)}>Tanlash</button>
              </td>
            {/each}
          </tr>
        </tbody>
      </table>
    </div>
  {/if}
</section>

<style>
  .table-wrap {
    overflow-x: auto;
  }
  table {
    width: 100%;
    border-collapse: collapse;
    min-width: 600px;
  }
  th,
  td {
    border: 2px solid var(--border-color);
    padding: 0.8rem;
    text-align: left;
    vertical-align: top;
  }
  th {
    background: var(--bg-highlight);
  }
</style>
