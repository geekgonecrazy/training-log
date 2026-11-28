<script lang="ts">
  import { scale } from 'svelte/transition';
  import { authStore } from '$lib/stores/auth';
  import { goto } from '$app/navigation';
  import Icon from './Icon.svelte';

  export let title: string = '';
  export let back: string | null = null;
  // showAccount renders the account dropdown, the typical-app pattern: the
  // icon opens a menu with the user's identity, quick links (account,
  // security) and sign out. Sign out lives ONLY here — never a page button.
  export let showAccount: boolean = true;
  // When variant === 'large', the title renders below the bar in display size.
  export let variant: 'compact' | 'large' = 'compact';

  let menuOpen = false;

  function nav(path: string) {
    menuOpen = false;
    goto(path);
  }

  async function logout() {
    menuOpen = false;
    await authStore.logout();
    goto('/login');
  }

  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') menuOpen = false;
  }
</script>

<svelte:window on:keydown={onKeydown} />

<header class="app-bar">
  {#if back}
    <a href={back} class="btn icon ghost" aria-label="Back">
      <Icon name="chevron-left" size={22} />
    </a>
  {/if}

  {#if variant === 'compact' && title}
    <h1>{title}</h1>
  {:else if variant === 'compact'}
    <!-- Top-level pages: brand mark + wordmark instead of an empty title. -->
    <a class="brand" href="/" aria-label="Training Log home">
      <img src="/logo.png" alt="" width={28} height={28} />
      <span>Training Log</span>
    </a>
  {/if}
  <div class="grow"></div>

  {#if showAccount && $authStore.user}
    <div class="account-wrap">
      <button
        class="btn icon ghost"
        on:click={() => (menuOpen = !menuOpen)}
        aria-label="Account menu"
        aria-expanded={menuOpen}
        class:active={menuOpen}
      >
        <Icon name="user" size={20} />
      </button>

      {#if menuOpen}
        <button class="menu-backdrop" on:click={() => (menuOpen = false)} aria-label="Close menu" tabindex="-1"></button>
        <div class="menu" role="menu" aria-label="Account" in:scale={{ duration: 130, start: 0.94 }}>
          <div class="menu-identity">
            <span class="menu-avatar"><Icon name="user" size={18} /></span>
            <div class="menu-id-text">
              <strong>{$authStore.user?.name || '—'}</strong>
              <div class="menu-email">{$authStore.user?.email}</div>
            </div>
          </div>

          <button class="menu-item" role="menuitem" on:click={() => nav('/account/edit')}>
            <Icon name="pencil" size={17} />
            <span>Edit profile</span>
          </button>
          <button class="menu-item" role="menuitem" on:click={() => nav('/account/security')}>
            <Icon name="shield" size={17} />
            <span>Security</span>
          </button>

          <div class="menu-divider"></div>

          <button class="menu-item menu-signout" role="menuitem" on:click={logout}>
            <Icon name="logout" size={17} />
            <span>Sign out</span>
          </button>
        </div>
      {/if}
    </div>
  {/if}
</header>

<style>
  .brand {
    display: flex;
    align-items: center;
    gap: 0.55rem;
    text-decoration: none;
    color: var(--text);
    font-size: 1.05rem;
    font-weight: 700;
    letter-spacing: -0.005em;
  }
  .brand img {
    border-radius: 8px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.4);
  }

  .account-wrap {
    position: relative;
    display: flex;
  }
  .account-wrap .btn.active {
    color: var(--accent);
  }

  .menu-backdrop {
    position: fixed;
    inset: 0;
    z-index: 40;
    background: transparent;
    border: none;
    padding: 0;
    cursor: default;
  }

  .menu {
    position: absolute;
    top: calc(100% + 10px);
    right: 0;
    z-index: 45;
    min-width: 250px;
    background: var(--bg-elevated);
    border: 1px solid var(--hairline-strong);
    border-radius: var(--radius);
    box-shadow:
      var(--shadow-card),
      0 24px 48px -20px rgba(0, 0, 0, 0.8);
    padding: 0.45rem;
    display: flex;
    flex-direction: column;
    transform-origin: top right;
  }

  .menu-identity {
    display: flex;
    align-items: center;
    gap: 0.65rem;
    padding: 0.55rem 0.55rem 0.7rem;
    border-bottom: 1px solid var(--hairline);
    margin-bottom: 0.35rem;
  }
  .menu-avatar {
    width: 38px;
    height: 38px;
    border-radius: 12px;
    flex-shrink: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--accent);
    background: rgba(0, 210, 168, 0.08);
    border: 1px solid rgba(0, 210, 168, 0.25);
  }
  .menu-id-text {
    min-width: 0;
  }
  .menu-id-text strong {
    display: block;
    font-size: 0.95rem;
    line-height: 1.25;
  }
  .menu-email {
    font-size: 0.8rem;
    color: var(--muted);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .menu-item {
    display: flex;
    align-items: center;
    gap: 0.65rem;
    width: 100%;
    min-height: 44px;
    padding: 0.55rem 0.65rem;
    border: none;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-2);
    font: inherit;
    font-size: 0.95rem;
    font-weight: 500;
    text-align: left;
    cursor: pointer;
    transition: background 0.12s ease, color 0.12s ease;
  }
  .menu-item :global(svg) {
    color: var(--muted);
    flex-shrink: 0;
    transition: color 0.12s ease;
  }
  .menu-item:hover {
    background: var(--surface-2);
    color: var(--text);
  }
  .menu-item:hover :global(svg) {
    color: var(--accent);
  }
  .menu-item:active {
    transform: scale(0.98);
  }

  .menu-divider {
    height: 1px;
    background: var(--hairline);
    margin: 0.35rem 0.45rem;
  }

  .menu-signout,
  .menu-signout :global(svg) {
    color: var(--bad);
  }
  .menu-signout:hover,
  .menu-signout:hover :global(svg) {
    color: var(--bad);
    background: rgba(248, 113, 113, 0.08);
  }
</style>
