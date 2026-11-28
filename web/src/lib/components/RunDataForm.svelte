<script lang="ts">
  // Run/walk session data entry. Durations are entered in minutes, distances
  // in miles; the caller converts to meters/seconds on submit (see RunData).
  // Walking figures, running percentages and pace are derived live.
  import type { RunData } from '$lib/api/types';
  import { METERS_PER_MILE, formatMiles, formatDuration, formatPace } from '$lib/util/format';

  export let data: RunData;

  // Derived — everything the request doesn't store is computed here.
  $: totalM = data.distanceMi != null ? data.distanceMi * METERS_PER_MILE : null;
  $: runM = data.runDistanceMi != null ? data.runDistanceMi * METERS_PER_MILE : null;
  $: totalSec = data.durationMin != null ? Math.round(data.durationMin * 60) : null;
  $: runSec = data.runDurationMin != null ? Math.round(data.runDurationMin * 60) : null;
  $: pace = formatPace(totalSec ?? undefined, totalM ?? undefined);
  $: runDistPct = totalM && runM != null && totalM > 0 ? Math.round((runM / totalM) * 100) : null;
  $: runTimePct = totalSec && runSec != null && totalSec > 0 ? Math.round((runSec / totalSec) * 100) : null;
  $: walkM = totalM != null && runM != null ? Math.max(0, totalM - runM) : null;
  $: walkSec = totalSec != null && runSec != null ? Math.max(0, totalSec - runSec) : null;
</script>

<div class="stack">
  <div class="run-grid">
    <div class="field">
      <label for="run-total-dist">Total distance (mi)</label>
      <input id="run-total-dist" type="number" min="0" step="0.1" bind:value={data.distanceMi} placeholder="2.5" />
    </div>
    <div class="field">
      <label for="run-total-dur">Total duration (min)</label>
      <input id="run-total-dur" type="number" min="0" step="0.1" bind:value={data.durationMin} placeholder="30" />
    </div>
    <div class="field">
      <label for="run-dist">Running distance (mi)</label>
      <input id="run-dist" type="number" min="0" step="0.1" bind:value={data.runDistanceMi} placeholder="1.5" />
    </div>
    <div class="field">
      <label for="run-dur">Running duration (min)</label>
      <input id="run-dur" type="number" min="0" step="0.1" bind:value={data.runDurationMin} placeholder="15" />
    </div>
    <div class="field">
      <label for="run-longest">Longest continuous run (min)</label>
      <input id="run-longest" type="number" min="0" step="0.1" bind:value={data.longestRunMin} placeholder="8" />
    </div>
    <div class="field">
      <label for="run-avg-hr">Avg heart rate (optional)</label>
      <input id="run-avg-hr" type="number" min="0" bind:value={data.avgHr} placeholder="150" />
    </div>
    <div class="field">
      <label for="run-max-hr">Max heart rate (optional)</label>
      <input id="run-max-hr" type="number" min="0" bind:value={data.maxHr} placeholder="175" />
    </div>
  </div>

  <div class="card run-stats">
    {#if pace || runDistPct !== null || walkM !== null}
      <div class="stat"><strong class="tabular">{pace ?? '—'}</strong><span class="muted">avg pace</span></div>
      <div class="stat"><strong class="tabular">{runDistPct !== null ? `${runDistPct}%` : '—'}</strong><span class="muted">distance running</span></div>
      <div class="stat"><strong class="tabular">{runTimePct !== null ? `${runTimePct}%` : '—'}</strong><span class="muted">time running</span></div>
      <div class="stat"><strong class="tabular">{walkM !== null ? formatMiles(walkM) : '—'}</strong><span class="muted">walked</span></div>
      <div class="stat"><strong class="tabular">{walkSec !== null ? formatDuration(walkSec) : '—'}</strong><span class="muted">walking</span></div>
    {:else}
      <span class="muted">Enter what you know — pace and run/walk splits calculate automatically.</span>
    {/if}
  </div>
</div>

<style>
  .run-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0 0.75rem;
  }
  .run-grid .field { margin-bottom: 0.6rem; }
  .run-stats {
    display: flex;
    gap: 1rem;
    flex-wrap: wrap;
    padding: 0.6rem 0.9rem;
  }
  .stat { display: flex; flex-direction: column; gap: 0.1rem; font-size: 0.9rem; }
  .stat .muted { font-size: 0.72rem; }
</style>
