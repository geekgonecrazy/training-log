<script lang="ts">
  // Rate of Perceived Exertion, 1 (very easy) .. 10 (maximum effort).
  // Optional: clicking the selected value again clears it.
  export let value: number | null = null;
  export let onPick: (v: number | null) => void = () => {};

  const HINTS: Record<number, string> = {
    1: 'Very easy',
    2: 'Easy',
    3: 'Light effort',
    4: 'Getting harder',
    5: 'Moderate',
    6: 'Somewhat hard',
    7: 'Hard',
    8: 'Very hard',
    9: 'Near maximum',
    10: 'Maximum effort'
  };

  function pick(v: number) {
    const next = value === v ? null : v;
    value = next;
    onPick(next);
  }
</script>

<div class="rpe">
  <div class="rpe-scale" role="group" aria-label="Rate of perceived exertion, 1 to 10">
    {#each Array(10) as _, i}
      {@const v = i + 1}
      <button
        type="button"
        class="rpe-btn"
        class:on={value === v}
        class:hard={v >= 8}
        aria-pressed={value === v}
        aria-label={`RPE ${v}: ${HINTS[v]}`}
        on:click={() => pick(v)}
      >{v}</button>
    {/each}
  </div>
  <div class="muted rpe-hint" style="font-size: 0.8rem;">
    {value ? `RPE ${value} — ${HINTS[value].toLowerCase()}` : 'Optional — tap to rate effort (1 very easy, 10 max)'}
  </div>
</div>

<style>
  .rpe-scale { display: flex; gap: 5px; flex-wrap: wrap; }
  .rpe-btn {
    min-width: 34px;
    padding: 0.45rem 0;
    border-radius: 10px;
    font-size: 0.85rem;
    font-weight: 700;
    background: var(--surface-2);
    border: 1px solid var(--hairline);
    color: var(--muted);
    cursor: pointer;
  }
  .rpe-btn.on {
    background: var(--accent);
    border-color: var(--accent);
    color: #071a16;
  }
  .rpe-btn.hard:not(.on) {
    color: var(--warn);
  }
  .rpe-hint { margin-top: 0.35rem; }
</style>
