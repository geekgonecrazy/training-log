<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import SupplementForm from '$lib/components/SupplementForm.svelte';
  import { supplements, routines as routinesApi } from '$lib/api/endpoints';
  import type { Routine } from '$lib/api/types';

  let routines: Routine[] = [];
  // Optional ?routine= query (e.g. coming from a routine page's "add
  // supplement") pre-selects the routine link.
  const preselect = $page.url.searchParams.get('routine') ?? '';

  onMount(async () => {
    const r = await routinesApi.list();
    routines = r.routines ?? [];
  });
</script>

<div class="app-shell">
  <SupplementForm
    initial={{ routineIds: preselect ? [preselect] : [] }}
    {routines}
    submitLabel="Create"
    onSubmit={async (input) => {
      await supplements.create(input);
      goto(preselect ? '/routines/' + preselect : '/supplements');
    }}
  />
</div>
