<script lang="ts">
  import '../app.css';
  import { onMount } from 'svelte';
  import { authStore } from '$lib/stores/auth';
  import { goto } from '$app/navigation';
  import { page } from '$app/stores';

  // Root layout: only handles auth gating + global CSS. Group layouts handle
  // chrome (tabbar / fullscreen). The route file system maps:
  //   /login                    → src/routes/login/+page.svelte
  //   /, /exercises, etc.       → src/routes/(app)/...   (with tabbar)
  //   /run/:id, /:exId/do, ...  → src/routes/(runner)/... (no tabbar)

  let initialized = false;

  onMount(async () => {
    await authStore.refresh();
    initialized = true;

    // Migration: an older deploy registered its worker at /sw.js; that file
    // no longer exists (and the server now 404s missing assets instead of
    // serving HTML). A stale /sw.js worker can never update — drop it so the
    // current /service-worker.js registration controls the page.
    if ('serviceWorker' in navigator) {
      try {
        // autoUpdate: new workers activate immediately (skipWaiting +
        // clientsClaim in the SW). When a fresh worker claims this
        // already-loaded page, reload once so the user is never left
        // staring at a stale shell after a deploy. The sessionStorage
        // guard prevents a reload loop; it resets per session, so each
        // session takes one reload at most.
        let reloaded = sessionStorage.getItem('sw-reloaded') === '1';
        navigator.serviceWorker.addEventListener('controllerchange', () => {
          if (reloaded || !navigator.serviceWorker.controller) return;
          reloaded = true;
          sessionStorage.setItem('sw-reloaded', '1');
          window.location.reload();
        });

        // Migration: an older deploy registered its worker at /sw.js; that
        // file no longer exists (and the server now 404s missing assets
        // instead of serving HTML). A stale /sw.js worker can never update —
        // drop it so the current /service-worker.js registration controls
        // the page.
        for (const reg of await navigator.serviceWorker.getRegistrations()) {
          if (reg.active?.scriptURL.endsWith('/sw.js')) await reg.unregister();
        }

        const { registerSW } = await import('virtual:pwa-register');
        registerSW({ immediate: true });
      } catch {
        // PWA module not available (dev or unsupported env) — ignore.
      }
    }
  });

  $: isLogin = $page.url.pathname === '/login';

  $: if (initialized && !$authStore.user && !isLogin) {
    // Preserve the destination (e.g. /connect?next=… OAuth continuation) so
    // sign-in can return the user to where the flow needs them.
    const target = $page.url.pathname + $page.url.search;
    goto('/login?next=' + encodeURIComponent(target));
  }
  $: if (initialized && $authStore.user && isLogin) {
    // OAuth continuation: ?next= sends the browser back into the authorize
    // flow (a server endpoint, so a full navigation — not goto()).
    const next = $page.url.searchParams.get('next');
    if (next && next.startsWith('/') && !next.startsWith('//')) {
      window.location.href = next;
    } else {
      goto('/');
    }
  }
</script>

{#if !initialized}
  <div class="app-shell">
    <p class="muted">Loading…</p>
  </div>
{:else if $authStore.user || isLogin}
  <slot />
{/if}
