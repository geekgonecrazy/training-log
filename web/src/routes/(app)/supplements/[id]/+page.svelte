<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import SupplementForm from '$lib/components/SupplementForm.svelte';
  import { supplements, routines as routinesApi } from '$lib/api/endpoints';
  import type { Supplement, Routine } from '$lib/api/types';

  let supplement: Supplement | null = null;
  let routines: Routine[] = [];
  let loading = true;

  $: id = $page.params.id as string;

  onMount(async () => {
    const [s, r] = await Promise.all([supplements.get(id), routinesApi.list()]);
    supplement = s.supplement;
    routines = r.routines ?? [];
    loading = false;
  });

  async function archive() {
    if (!confirm('Archive this supplement?')) return;
    await supplements.archive(id);
    goto('/supplements');
  }
</script>

<div class="app-shell">
  {#if loading}
    <p class="muted">Loading…</p>
  {:else if supplement}
    <SupplementForm
      initial={supplement}
      {routines}
      submitLabel="Save"
      onSubmit={async (input) => {
        await supplements.update(id, input);
        goto('/supplements');
      }}
    />

    <div style="margin-top: 2rem;">
      <button class="danger" on:click={archive}>Archive</button>
    </div>
  {/if}
</div>
