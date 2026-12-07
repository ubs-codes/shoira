<script>
  import { api, setToken } from '../api.js';

  let { onClose, onSuccess } = $props();

  let mode = $state('login');
  let fullName = $state('');
  let phone = $state('');
  let password = $state('');
  let role = $state('guest');
  let age = $state(45);
  let loading = $state(false);
  let error = $state('');

  function fillDemo(p, pass) {
    mode = 'login';
    phone = p;
    password = pass;
    error = '';
  }

  async function submit(e) {
    e.preventDefault();
    loading = true;
    error = '';
    try {
      const res =
        mode === 'login'
          ? await api.login({ phone, password })
          : await api.register({ full_name: fullName, phone, password, role, age: Number(age) });
      setToken(res.token);
      onSuccess(res.user);
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }
</script>

<div class="modal-backdrop" role="dialog" aria-modal="true" aria-label="Kirish oynasi">
  <div class="card modal-box stack">
    <div class="row" style="justify-content: space-between;">
      <h2>{mode === 'login' ? 'Tizimga kirish' : "Ro'yxatdan o'tish"}</h2>
      <button class="btn btn-outline" onclick={onClose}>Yopish</button>
    </div>

    <div class="row">
      <button class={mode === 'login' ? 'btn' : 'btn btn-outline'} onclick={() => (mode = 'login')}>
        Kirish
      </button>
      <button class={mode === 'register' ? 'btn' : 'btn btn-outline'} onclick={() => (mode = 'register')}>
        Ro'yxatdan o'tish
      </button>
    </div>

    {#if error}
      <div class="alert alert-error">{error}</div>
    {/if}

    <form class="stack" onsubmit={submit}>
      {#if mode === 'register'}
        <div>
          <label for="reg-name">Ism-familiya</label>
          <input id="reg-name" bind:value={fullName} required placeholder="Masalan: Rustam Sobirov" />
        </div>

        <div class="grid-2">
          <div>
            <label for="reg-role">Rolingiz</label>
            <select id="reg-role" bind:value={role}>
              <option value="guest">Ijaraga oluvchi (Mehmon)</option>
              <option value="host">Ijaraga beruvchi (Uy egasi)</option>
            </select>
          </div>
          <div>
            <label for="reg-age">Yoshingiz (rang moslashuvi uchun)</label>
            <input id="reg-age" type="number" min="1" max="119" bind:value={age} required />
          </div>
        </div>
      {/if}

      <div>
        <label for="auth-phone">Telefon raqam</label>
        <input id="auth-phone" bind:value={phone} required placeholder="+998901000004" />
      </div>

      <div>
        <label for="auth-pass">Parol</label>
        <input id="auth-pass" type="password" bind:value={password} required placeholder="Kamida 4 ta belgi" />
      </div>

      <button class="btn" type="submit" disabled={loading}>
        {loading ? 'Kuting...' : mode === 'login' ? 'Kirish' : "Ro'yxatdan o'tish"}
      </button>
    </form>

    <div class="demo-box stack">
      <strong>Tezkor demo hisoblar:</strong>
      <div class="row">
        <button type="button" class="btn btn-outline" onclick={() => fillDemo('+998901000001', 'admin123')}>
          Admin (34 yosh)
        </button>
        <button type="button" class="btn btn-outline" onclick={() => fillDemo('+998901000002', '123456')}>
          Uy egasi (52 yosh)
        </button>
        <button type="button" class="btn btn-outline" onclick={() => fillDemo('+998901000004', '123456')}>
          Mijoz (65 yosh)
        </button>
        <button type="button" class="btn btn-outline" onclick={() => fillDemo('+998901000005', '123456')}>
          Mijoz (27 yosh)
        </button>
      </div>
    </div>
  </div>
</div>

<style>
  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.65);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 1rem;
    z-index: 50;
  }
  .modal-box {
    width: 100%;
    max-width: 560px;
    max-height: 92vh;
    overflow-y: auto;
    background: var(--bg-page);
  }
  .demo-box {
    border-top: 2px solid var(--border-color);
    padding-top: 0.75rem;
  }
</style>
