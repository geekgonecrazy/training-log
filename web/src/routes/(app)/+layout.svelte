<script lang="ts">
  import { page } from '$app/stores';
  import AppHeader from '$lib/components/AppHeader.svelte';
  import BottomNav from '$lib/components/BottomNav.svelte';

  // One persistent header for the whole group — pages no longer render their
  // own, so nothing remounts (or flickers) when switching tabs. Titles are
  // static per route; empty title = brand mark.
  const headerConfig: Record<string, { title?: string; back?: string }> = {
    '/': {},
    '/exercises': {},
    '/exercises/new': { title: 'New exercise', back: '/exercises' },
    '/exercises/[id]': { title: 'Edit exercise', back: '/exercises' },
    '/machines': { title: 'Machines', back: '/exercises' },
    '/routines': {},
    '/routines/new': { title: 'New routine', back: '/routines' },
    '/routines/[id]': { title: 'Edit routine', back: '/routines' },
    '/history': {},
    '/reports': {},
    '/account/edit': { title: 'Edit profile', back: '/' },
    '/account/security': { title: 'Security', back: '/' }
  };

  $: cfg = headerConfig[$page.route.id ?? ''] ?? {};
</script>

<AppHeader title={cfg.title ?? ''} back={cfg.back ?? null} />

<slot />
<BottomNav />
