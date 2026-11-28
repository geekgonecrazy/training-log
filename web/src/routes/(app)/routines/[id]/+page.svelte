<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import RoutineForm from '$lib/components/RoutineForm.svelte';
  import { exercises as exApi, routines, machines as machinesApi } from '$lib/api/endpoints';
  import type { Exercise, Routine, Machine } from '$lib/api/types';

  let routine: Routine | null = null;
  let allExercises: Exercise[] = [];
  let allMachines: Machine[] = [];
  let loading = true;

  $: id = $page.params.id;

  onMount(async () => {
    const [r, ex, m] = await Promise.all([routines.get(id), exApi.list(), machinesApi.list()]);
    routine = r.routine;
    allExercises = ex.exercises ?? [];
    allMachines = m.machines ?? [];
    loading = false;
  });

  async function archive() {
    if (!confirm('Archive this routine?')) return;
    await routines.archive(id);
    goto('/routines');
  }
</script>

<div class="app-shell">

  {#if loading}
    <p class="muted">Loading…</p>
  {:else if routine}
    <RoutineForm
      initial={routine}
      {allExercises}
      machines={allMachines}
      submitLabel="Save"
      onSubmit={async (input) => {
        await routines.update(id, input);
        goto('/routines');
      }}
    />

    <div style="margin-top: 2rem;">
      <a class="btn primary" href="/routines/{id}/start">Start routine</a>
      <button class="danger" on:click={archive} style="margin-left: 0.5rem;">Archive</button>
    </div>
  {/if}
</div>
