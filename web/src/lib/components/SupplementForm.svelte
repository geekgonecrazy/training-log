<script lang="ts">
  import type { Supplement, Routine, DayOfWeek } from '$lib/api/types';
  import type { SupplementInput } from '$lib/api/endpoints';
  import { DAY_ORDER, DAY_LABEL, timingLabel } from '$lib/util/format';

  export let initial: Partial<Supplement> = {};
  export let routines: Routine[] = [];
  export let onSubmit: (input: SupplementInput) => Promise<void>;
  export let submitLabel = 'Save';

  let name = initial.name ?? '';
  let dosage: number = initial.dosage ?? 1;
  let unit = initial.unit ?? '';
  let instructions = initial.instructions ?? '';
  let days: DayOfWeek[] = initial.days ?? [];
  let timing = initial.timing ?? 'SUPPLEMENT_TIMING_MORNING';
  let customTimingLabel = initial.customTimingLabel ?? '';
  // '' = independent (no routine link); the API treats 0 as detach.
  let routineId = initial.routineId ?? '';

  let busy = false;
  let error = '';

  function toggleDay(d: DayOfWeek) {
    days = days.includes(d) ? days.filter((x) => x !== d) : [...days, d];
  }

  async function submit() {
    busy = true;
    error = '';
    try {
      const input: SupplementInput = {
        name,
        dosage: Number(dosage) || 0,
        unit,
        instructions,
        days,
        timing,
        customTimingLabel: timing === 'SUPPLEMENT_TIMING_CUSTOM' ? customTimingLabel : ''
      };
      if (routineId) input.routineId = routineId;
      await onSubmit(input);
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

<form on:submit|preventDefault={submit} class="stack">
  <div class="field">
    <label for="sup-name">Name</label>
    <input id="sup-name" bind:value={name} required placeholder="Creatine" />
  </div>

  <div class="field">
    <label for="sup-dosage">Dosage</label>
    <div class="row" style="gap: 0.5rem;">
      <input id="sup-dosage" type="number" min="0" step="any" bind:value={dosage} placeholder="5" style="width: 7rem;" />
      <input
        bind:value={unit}
        placeholder="g"
        aria-label="Dosage unit"
        list="dosage-units"
        style="width: 7rem;"
      />
      <datalist id="dosage-units">
        <option value="g" />
        <option value="mg" />
        <option value="µg" />
        <option value="IU" />
        <option value="capsules" />
        <option value="ml" />
      </datalist>
    </div>
  </div>

  <div class="field">
    <label for="sup-timing">Timing</label>
    <select id="sup-timing" bind:value={timing}>
      <option value="SUPPLEMENT_TIMING_MORNING">Morning</option>
      <option value="SUPPLEMENT_TIMING_EVENING">Evening</option>
      <option value="SUPPLEMENT_TIMING_PRE_WORKOUT">Pre-workout</option>
      <option value="SUPPLEMENT_TIMING_POST_WORKOUT">Post-workout</option>
      <option value="SUPPLEMENT_TIMING_CUSTOM">Custom…</option>
    </select>
  </div>

  {#if timing === 'SUPPLEMENT_TIMING_CUSTOM'}
    <div class="field">
      <label for="sup-timing-label">Custom timing</label>
      <input id="sup-timing-label" bind:value={customTimingLabel} placeholder="With lunch" />
    </div>
  {/if}

  <div class="field">
    <div class="field-label" id="sup-days-label">Days (leave empty = every day with training? no — every day)</div>
    <div class="day-chips" role="group" aria-labelledby="sup-days-label">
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
      Optional — pick the days to take it. Empty = no fixed days (a routine-linked supplement follows its routine's schedule instead).
    </div>
  </div>

  <div class="field">
    <label for="sup-routine">Routine (optional)</label>
    <select id="sup-routine" bind:value={routineId}>
      <option value="">— Independent (own schedule) —</option>
      {#each routines as r}
        <option value={r.id}>{r.name}</option>
      {/each}
    </select>
  </div>

  <div class="field">
    <label for="sup-instructions">Instructions / notes</label>
    <textarea id="sup-instructions" rows="2" bind:value={instructions} placeholder="With food, cycles, etc."></textarea>
  </div>

  <button class="primary" type="submit" disabled={busy}>{busy ? '…' : submitLabel}</button>
  {#if error}<p class="error">{error}</p>{/if}
</form>

<style>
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
</style>
