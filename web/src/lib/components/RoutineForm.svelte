<script lang="ts">
  import type { Routine, Exercise, Machine, DayOfWeek } from '$lib/api/types';
  import type { RoutineInput } from '$lib/api/endpoints';
  import { DAY_ORDER, DAY_LABEL, exerciseGoalSummary } from '$lib/util/format';
  import Icon from '$lib/components/Icon.svelte';

  export let initial: Partial<Routine> = {};
  export let allExercises: Exercise[] = [];
  export let machines: Machine[] = [];
  export let onSubmit: (input: RoutineInput) => Promise<void>;
  export let submitLabel = 'Save';

  let name = initial.name ?? '';
  let selectedIds: string[] = (initial.items ?? []).map((it) => it.exerciseId);
  let alternateSets: boolean = initial.alternateSets ?? false;
  let days: DayOfWeek[] = initial.days ?? [];
  let busy = false;
  let error = '';

  $: exById = new Map(allExercises.map((e) => [e.id, e]));
  $: machineById = new Map(machines.map((m) => [m.id, m]));

  // Unique machines across the selected exercises — what you need to grab.
  $: machineIds = [
    ...new Set(
      selectedIds
        .map((id) => exById.get(id)?.machineId)
        .filter((mid): mid is string => !!mid)
    )
  ];
  $: equipment = machineIds
    .map((mid) => machineById.get(mid))
    .filter((m): m is Machine => !!m);

  function toggleDay(d: DayOfWeek) {
    days = days.includes(d) ? days.filter((x) => x !== d) : [...days, d];
  }

  function addExercise(id: string) {
    if (!id) return;
    selectedIds = [...selectedIds, id];
  }

  function remove(idx: number) {
    selectedIds = selectedIds.filter((_, i) => i !== idx);
  }

  function move(idx: number, dir: -1 | 1) {
    const next = idx + dir;
    if (next < 0 || next >= selectedIds.length) return;
    const arr = [...selectedIds];
    [arr[idx], arr[next]] = [arr[next], arr[idx]];
    selectedIds = arr;
  }

  async function submit() {
    busy = true;
    error = '';
    try {
      await onSubmit({ name, exerciseIds: selectedIds, alternateSets, days });
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

  let pickerValue = '';
  $: if (pickerValue) {
    addExercise(pickerValue);
    pickerValue = '';
  }
</script>

<form on:submit|preventDefault={submit} class="stack">
  <div class="field">
    <label for="name">Name</label>
    <input id="name" bind:value={name} required />
  </div>

  <div class="field">
    <label>Exercises (in order)</label>
    {#if selectedIds.length === 0}
      <p class="muted">No exercises yet. Pick one below.</p>
    {:else}
      <div class="stack">
        {#each selectedIds as id, i (i + ':' + id)}
          {@const ex = exById.get(id)}
          {@const machine = ex?.machineId ? machineById.get(ex.machineId) : null}
          <div class="card row">
            <div class="grow">
              <strong>{i + 1}. <a class="ex-link" href="/exercises/{id}">{ex?.name ?? '?'}</a></strong>
              {#if ex}
                <div class="muted tabular" style="font-size: 0.85rem;">
                  {exerciseGoalSummary(ex)}
                  {#if machine} · {machine.name}{/if}
                </div>
              {/if}
              {#if ex?.instructions}
                <div class="muted ex-instructions">{ex.instructions}</div>
              {/if}
            </div>
            <button type="button" class="ghost" on:click={() => move(i, -1)} disabled={i === 0}>↑</button>
            <button
              type="button"
              class="ghost"
              on:click={() => move(i, 1)}
              disabled={i === selectedIds.length - 1}
            >
              ↓
            </button>
            <button type="button" class="danger" on:click={() => remove(i)}>×</button>
          </div>
        {/each}
      </div>
    {/if}
  </div>

  <div class="field">
    <label>Add exercise</label>
    <select bind:value={pickerValue}>
      <option value="">— Select —</option>
      {#each allExercises as e}
        <option value={e.id}>{e.name}</option>
      {/each}
    </select>
  </div>

  <div class="field">
    <div class="field-label" id="scheduled-days-label">Scheduled days</div>
    <div class="day-chips" role="group" aria-labelledby="scheduled-days-label">
      {#each DAY_ORDER as d}
        <button
          type="button"
          class="day-chip"
          class:on={days.includes(d)}
          aria-pressed={days.includes(d)}
          on:click={() => toggleDay(d)}
        >{DAY_LABEL[d]}</button>
      {/each}
    </div>
    <div class="muted" style="font-size: 0.85rem; margin-top: 0.3rem;">
      Optional — when this routine fits in your week.
    </div>
  </div>

  <div class="field">
    <div class="field-label">Equipment</div>
    {#if equipment.length === 0}
      <p class="muted" style="margin: 0;">No machines — bodyweight / free weights.</p>
    {:else}
      <div class="stack" style="gap: 0.5rem;">
        {#each equipment as m (m.id)}
          <div class="card row" style="padding: 0.6rem 0.9rem;">
            <span class="icon-circle"><Icon name="cog" size={16} /></span>
            <div class="grow">
              <strong>{m.name}</strong>
              {#if m.location}
                <div class="muted" style="font-size: 0.85rem;">{m.location}</div>
              {/if}
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </div>

  <label class="toggle-row card">
    <div class="grow">
      <strong>Alternate sets</strong>
      <div class="muted" style="font-size: 0.85rem; margin-top: 0.2rem;">
        Round-robin: do one set of each exercise, then loop. Off = finish all sets of one before moving on.
      </div>
    </div>
    <input type="checkbox" bind:checked={alternateSets} class="switch" />
  </label>

  <button class="primary" type="submit" disabled={busy}>{busy ? '…' : submitLabel}</button>
  {#if error}<p class="error">{error}</p>{/if}
</form>

<style>
  /* Exercise names link to their exercise page. */
  .ex-link { color: var(--accent); text-decoration: none; }
  .ex-link:hover { text-decoration: underline; }
  /* Long instructions get two lines, then ellipsis. */
  .ex-instructions {
    font-size: 0.8rem;
    margin-top: 0.2rem;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
  /* Same look as the global `label` style, for headings that don't label a
     single control (chip groups, informational sections). */
  .day-chips { display: flex; gap: 6px; flex-wrap: wrap; }
  .day-chip {
    min-width: 44px;
    padding: 0.45rem 0.6rem;
    border-radius: 10px;
    font-size: 0.85rem;
    font-weight: 600;
    background: var(--surface-2);
    border: 1px solid var(--hairline);
    color: var(--muted);
    cursor: pointer;
  }
  .day-chip.on {
    background: rgba(0, 210, 168, 0.12);
    border-color: rgba(0, 210, 168, 0.3);
    color: var(--accent);
  }
  .toggle-row {
    display: flex;
    align-items: center;
    gap: 1rem;
    cursor: pointer;
    user-select: none;
  }
  .switch {
    appearance: none;
    width: 48px;
    height: 28px;
    background: var(--surface-2);
    border: 1px solid var(--hairline);
    border-radius: 999px;
    position: relative;
    cursor: pointer;
    transition: background 0.15s ease, border-color 0.15s ease;
    flex-shrink: 0;
  }
  .switch::after {
    content: '';
    position: absolute;
    top: 2px;
    left: 2px;
    width: 22px;
    height: 22px;
    background: var(--text);
    border-radius: 50%;
    transition: transform 0.15s ease, background 0.15s ease;
  }
  .switch:checked {
    background: var(--accent);
    border-color: var(--accent);
  }
  .switch:checked::after {
    transform: translateX(20px);
    background: #071a16;
  }
</style>
