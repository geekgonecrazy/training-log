<script lang="ts">
  import { onMount } from 'svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { supplements as supApi, routines as routinesApi, reports } from '$lib/api/endpoints';
  import type { Supplement, Routine } from '$lib/api/types';
  import { routineDaysSummary, timingLabel } from '$lib/util/format';

  let items: Supplement[] = [];
  let routinesById: Map<string, Routine> = new Map();
  // 7-day adherence per supplement id, from the current weekly report.
  let adherence: Map<string, { pct: number; taken: number; scheduled: number }> = new Map();
  let loading = true;

  onMount(async () => {
    const [s, r, w] = await Promise.all([
      supApi.list(),
      routinesApi.list(),
      reports.weekly().catch(() => null)
    ]);
    items = s.supplements ?? [];
    routinesById = new Map((r.routines ?? []).map((x) => [x.id, x]));
    for (const roll of w?.report?.supplementRollups ?? []) {
      adherence.set(roll.supplementId, {
        pct: roll.adherencePct,
        taken: roll.taken,
        scheduled: roll.scheduled
      });
    }
    loading = false;
  });

  async function archive(s: Supplement) {
    if (!confirm(`Archive ${s.name}?`)) return;
    await supApi.archive(s.id);
    items = items.filter((x) => x.id !== s.id);
  }
</script>

<div class="app-shell">
  <div class="row" style="margin-bottom: 1rem;">
    <h1 class="title-large grow" style="margin: 0;">Supplements</h1>
    <a class="btn primary pill" href="/supplements/new"><Icon name="plus" size={16} />New</a>
  </div>

  {#if loading}
    <div class="card muted">Loading…</div>
  {:else if items.length === 0}
    <div class="empty-state card">
      <span class="icon-circle"><Icon name="pill" size={32} /></span>
      <h2 style="margin-top:0;">No supplements yet</h2>
      <p>Creatine, vitamin D, protein — define them once and check them off daily.</p>
      <a class="btn primary" href="/supplements/new" style="margin-top: 0.75rem;">
        <Icon name="plus" size={18} /> Add a supplement
      </a>
    </div>
  {:else}
    <div class="list">
      {#each items as s (s.id)}
        <div class="card row" style="padding: 0.75rem 1rem;">
          <a href="/supplements/{s.id}" style="text-decoration: none; color: inherit;" class="row grow">
            <span class="icon-circle"><Icon name="pill" size={20} /></span>
            <div class="grow">
              <strong>{s.name}</strong>
              <div class="muted tabular" style="font-size: 0.85rem;">
                {s.dosage}{s.unit ? ` ${s.unit}` : ''}
                {#if timingLabel(s.timing, s.customTimingLabel)} · {timingLabel(s.timing, s.customTimingLabel)}{/if}
              </div>
              {#if s.routineIds?.length > 0}
                <div class="muted" style="font-size: 0.8rem;">
                  with {s.routineIds.map((rid) => routinesById.get(rid)?.name ?? '?').join(', ')}
                </div>
              {:else}
                <div class="muted" style="font-size: 0.8rem;">{routineDaysSummary(s.days) || 'independent'}</div>
              {/if}
            </div>
          </a>
          <div class="row" style="gap: 0.4rem; align-items: center;">
            {#if adherence.get(s.id)}
              {@const a = adherence.get(s.id)}
              <span class="badge {a && a.pct >= 80 ? 'good' : a && a.pct > 0 ? 'warn-badge' : ''}"
                    style="font-size: 0.75rem;">
                {a?.pct != null ? `${Math.round(a.pct)}%` : ''}{a ? ` · ${a.taken}/${a.scheduled}` : ''}
              </span>
            {/if}
            <button class="ghost icon" style="color: var(--bad);" on:click={() => archive(s)} aria-label="Archive">
              <Icon name="trash" size={16} />
            </button>
          </div>
        </div>
      {/each}
    </div>
    <p class="muted" style="font-size: 0.8rem;">Adherence = taken / scheduled days, this week.</p>
  {/if}
</div>

<style>
  .warn-badge {
    background: rgba(245, 158, 11, 0.1);
    border-color: rgba(245, 158, 11, 0.3);
    color: var(--warn);
  }
</style>
