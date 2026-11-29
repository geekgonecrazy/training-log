<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import RoutineForm from '$lib/components/RoutineForm.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { exercises as exApi, routines, machines as machinesApi, supplements as supplementsApi } from '$lib/api/endpoints';
  import type { Exercise, Routine, Machine, Supplement } from '$lib/api/types';
  import { timingLabel } from '$lib/util/format';

  let routine: Routine | null = null;
  let allExercises: Exercise[] = [];
  let allMachines: Machine[] = [];
  let allSupplements: Supplement[] = [];
  let attachId = '';
  let busySup = '';
  let loading = true;

  $: id = $page.params.id;

  onMount(async () => {
    const [r, ex, m, s] = await Promise.all([
      routines.get(id),
      exApi.list(),
      machinesApi.list(),
      supplementsApi.list()
    ]);
    routine = r.routine;
    allExercises = ex.exercises ?? [];
    allMachines = m.machines ?? [];
    allSupplements = s.supplements ?? [];
    loading = false;
  });

  $: linkedSupplements = allSupplements.filter((sup) => sup.routineIds?.includes(id as string));
  // Supplements that could be attached here (attaching doesn't remove links
  // to other routines — many-to-many).
  $: attachable = allSupplements.filter((sup) => !sup.routineIds?.includes(id as string));

  function toInput(s: Supplement, routineIds: string[]) {
    return {
      name: s.name,
      dosage: s.dosage,
      unit: s.unit,
      instructions: s.instructions,
      days: s.days,
      timing: s.timing,
      customTimingLabel: s.customTimingLabel,
      routineIds
    };
  }

  async function attachSupplement() {
    if (!attachId) return;
    const s = allSupplements.find((x) => x.id === attachId);
    if (!s) return;
    busySup = s.id;
    try {
      const ids = [...(s.routineIds ?? []), id as string];
      await supplementsApi.update(s.id, toInput(s, ids));
      allSupplements = allSupplements.map((x) => (x.id === s.id ? { ...x, routineIds: ids } : x));
      attachId = '';
    } finally {
      busySup = '';
    }
  }

  async function detachSupplement(s: Supplement) {
    busySup = s.id;
    try {
      const ids = (s.routineIds ?? []).filter((rid) => rid !== id);
      await supplementsApi.update(s.id, toInput(s, ids));
      allSupplements = allSupplements.map((x) => (x.id === s.id ? { ...x, routineIds: ids } : x));
    } finally {
      busySup = '';
    }
  }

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
      supplements={allSupplements}
      submitLabel="Save"
      onSubmit={async (input) => {
        await routines.update(id, input);
        goto('/routines');
      }}
    />

    <div style="margin-top: 2rem;">
      <h3 style="margin: 0 0 0.5rem;">Supplements</h3>
      {#if linkedSupplements.length === 0 && attachable.length === 0}
        <p class="muted" style="font-size: 0.85rem;">
          No supplements defined yet. <a href="/supplements/new?routine={id}">Add one</a> — pre-workout and post-workout supplements show up when you run this routine.
        </p>
      {:else}
        {#if linkedSupplements.length === 0}
          <p class="muted" style="font-size: 0.85rem;">None linked yet — attach one below so it's prompted with this routine.</p>
        {/if}
        <div class="list" style="margin-bottom: 0.75rem;">
          {#each linkedSupplements as s (s.id)}
            <div class="card row" style="padding: 0.6rem 0.9rem;">
              <a class="row grow" href="/supplements/{s.id}" style="text-decoration: none; color: inherit;">
                <span class="icon-circle"><Icon name="pill" size={16} /></span>
                <div class="grow">
                  <strong>{s.name}</strong>
                  <div class="muted tabular" style="font-size: 0.85rem;">
                    {s.dosage}{s.unit ? ` ${s.unit}` : ''}{timingLabel(s.timing, s.customTimingLabel) ? ` · ${timingLabel(s.timing, s.customTimingLabel)}` : ''}
                  </div>
                </div>
              </a>
              <button class="ghost" style="min-height: 0; padding: 0.35rem 0.7rem;" disabled={busySup === s.id} on:click={() => detachSupplement(s)}>
                {busySup === s.id ? '…' : 'Remove'}
              </button>
            </div>
          {/each}
        </div>

        {#if attachable.length > 0}
          <div class="row" style="gap: 0.5rem;">
            <select bind:value={attachId} class="grow" aria-label="Attach an existing supplement">
              <option value="">— Attach an existing supplement —</option>
              {#each attachable as s (s.id)}
                <option value={s.id}>{s.name}{s.routineIds?.length ? ' (also with other routines)' : ''}</option>
              {/each}
            </select>
            <button class="primary" style="min-height: 0;" disabled={!attachId || busySup !== ''} on:click={attachSupplement}>Add</button>
            <a class="btn primary" href="/supplements/new?routine={id}">New…</a>
          </div>
        {:else}
          <a class="btn primary" href="/supplements/new?routine={id}">New supplement…</a>
        {/if}
      {/if}
    </div>

    <div style="margin-top: 2rem;">
      <a class="btn primary" href="/routines/{id}/start">Start routine</a>
      <button class="danger" on:click={archive} style="margin-left: 0.5rem;">Archive</button>
    </div>
  {/if}
</div>
