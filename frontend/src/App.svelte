<script>
  import { onMount } from 'svelte';
  import { api, getToken, setToken } from './lib/api.js';
  import { applyAgeTheme } from './lib/theme.js';
  import Header from './lib/components/Header.svelte';
  import AuthModal from './lib/components/AuthModal.svelte';
  import PropertyList from './lib/components/PropertyList.svelte';
  import PropertyDetail from './lib/components/PropertyDetail.svelte';
  import CompareView from './lib/components/CompareView.svelte';
  import BookingsView from './lib/components/BookingsView.svelte';
  import HostPanel from './lib/components/HostPanel.svelte';
  import AdminPanel from './lib/components/AdminPanel.svelte';

  let user = $state(null);
  let activeTab = $state('list');
  let selectedPropertyId = $state(null);
  let showAuth = $state(false);
  let ageValue = $state(45);

  let sanatoriums = $state([]);
  let amenities = $state([]);
  let properties = $state([]);
  let loadingProps = $state(true);
  let globalError = $state('');

  let selectedSanatoriumId = $state('');
  let selectedAmenityIds = $state([]);
  let minPrice = $state('');
  let maxPrice = $state('');
  let sortBy = $state('price_asc');
  let compareIds = $state([]);
  let comparedProperties = $state([]);

  function setAge(age) {
    ageValue = age;
    applyAgeTheme(age);
  }

  async function initSession() {
    applyAgeTheme(ageValue);
    if (getToken()) {
      try {
        const me = await api.me();
        user = me;
        setAge(me.age);
      } catch {
        setToken('');
      }
    }
  }

  function buildPropertyQuery() {
    return {
      sanatorium_id: selectedSanatoriumId,
      amenity_ids: selectedAmenityIds.join(','),
      min_price: minPrice,
      max_price: maxPrice,
      sort: sortBy
    };
  }

  async function syncComparedProperties() {
    if (compareIds.length === 0) {
      comparedProperties = [];
      return;
    }
    try {
      comparedProperties = await api.listProperties({ compare_ids: compareIds.join(',') });
    } catch {
      comparedProperties = properties.filter((p) => compareIds.includes(p.id));
    }
  }

  async function loadCatalog() {
    loadingProps = true;
    globalError = '';
    try {
      const [sans, amens, props] = await Promise.all([
        api.listSanatoriums(),
        api.listAmenities(),
        api.listProperties(buildPropertyQuery())
      ]);
      sanatoriums = sans;
      amenities = amens;
      properties = props;
      await syncComparedProperties();
    } catch (err) {
      globalError = `Server bilan ulanishda xatolik: ${err.message}`;
    } finally {
      loadingProps = false;
    }
  }

  async function reloadProperties() {
    loadingProps = true;
    try {
      properties = await api.listProperties(buildPropertyQuery());
      await syncComparedProperties();
    } catch (err) {
      globalError = err.message;
    } finally {
      loadingProps = false;
    }
  }

  onMount(() => {
    initSession();
    loadCatalog();
  });

  function handleFilterChange({
    sanatoriumId = selectedSanatoriumId,
    amenityIds = selectedAmenityIds,
    min = minPrice,
    max = maxPrice,
    sort = sortBy
  }) {
    selectedSanatoriumId = sanatoriumId;
    selectedAmenityIds = amenityIds;
    minPrice = min;
    maxPrice = max;
    sortBy = sort;
    reloadProperties();
  }

  function handleToggleCompare(id) {
    if (compareIds.includes(id)) {
      compareIds = compareIds.filter((x) => x !== id);
    } else if (compareIds.length < 3) {
      compareIds = [...compareIds, id];
    }
    syncComparedProperties();
  }

  function openProperty(id) {
    selectedPropertyId = id;
    activeTab = 'detail';
  }

  function handleAuthSuccess(u) {
    user = u;
    setAge(u.age);
    showAuth = false;
  }

  function handleLogout() {
    setToken('');
    user = null;
    if (activeTab === 'bookings' || activeTab === 'host' || activeTab === 'admin') {
      activeTab = 'list';
    }
  }
</script>

<Header
  {user}
  {activeTab}
  compareCount={compareIds.length}
  {ageValue}
  onNavigate={(tab) => (activeTab = tab)}
  onAgeChange={(age) => setAge(age)}
  onOpenAuth={() => (showAuth = true)}
  onLogout={handleLogout}
/>

<main class="container stack">
  {#if globalError}
    <div class="alert alert-error">{globalError}</div>
  {/if}

  {#if activeTab === 'list'}
    <PropertyList
      {properties}
      {sanatoriums}
      {amenities}
      {selectedSanatoriumId}
      {selectedAmenityIds}
      {minPrice}
      {maxPrice}
      {sortBy}
      {compareIds}
      loading={loadingProps}
      onFilterChange={handleFilterChange}
      onToggleCompare={handleToggleCompare}
      onSelectProperty={openProperty}
      onOpenCompare={() => (activeTab = 'compare')}
    />
  {:else if activeTab === 'detail' && selectedPropertyId}
    <PropertyDetail
      propertyId={selectedPropertyId}
      {user}
      onBack={() => (activeTab = 'list')}
      onRequireAuth={() => (showAuth = true)}
    />
  {:else if activeTab === 'compare'}
    <CompareView
      properties={comparedProperties}
      allAmenities={amenities}
      onSelectProperty={openProperty}
      onRemoveCompare={handleToggleCompare}
      onBack={() => (activeTab = 'list')}
    />
  {:else if activeTab === 'bookings' && user}
    <BookingsView {user} />
  {:else if activeTab === 'host' && user?.role === 'host'}
    <HostPanel {user} {sanatoriums} {amenities} {properties} onRefresh={loadCatalog} />
  {:else if activeTab === 'admin' && user?.role === 'admin'}
    <AdminPanel {sanatoriums} {amenities} {properties} onRefresh={loadCatalog} />
  {/if}
</main>

{#if showAuth}
  <AuthModal onClose={() => (showAuth = false)} onSuccess={handleAuthSuccess} />
{/if}
