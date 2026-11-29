<script lang="ts">
  import { onMount } from 'svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { exercises as exercisesApi, routines as routinesApi, supplements as supplementsApi } from '$lib/api/endpoints';
  import type { Exercise, Routine, Supplement, SupplementIntake, IntakeStatus, ActiveRoutineRun } from '$lib/api/types';
  import { setupOfflineFlush, flushOfflineQueue, pendingWrites } from '$lib/api/offline';
  import { authStore } from '$lib/stores/auth';
  import { exerciseGoalSummary, kindIcon, routineDaysSummary, todayDay, dayIndex, timingLabel } from '$lib/util/format';

  let exs: Exercise[] = [];
  let rts: Routine[] = [];
  let sups: Supplement[] = [];
  let activeRuns: ActiveRoutineRun[] = [];
  // Today's intake state per supplement id (latest intake wins).
  let intakeState: Map<string, IntakeStatus> = new Map();
  let pending = 0;
  let loading = true;

  onMount(async () => {
    // The service worker owns the offline write queue; we just show the count
    // and poke it to flush. Replayed writes announce themselves as a
    // QUEUE_FLUSHED message.
    setupOfflineFlush(() => void recount());
    const dayStart = new Date();
    dayStart.setHours(0, 0, 0, 0);
    const dayEnd = new Date(dayStart);
    dayEnd.setDate(dayStart.getDate() + 1);
    const [a, b, s, i, ar] = await Promise.all([
      exercisesApi.list(),
      routinesApi.list(),
      supplementsApi.list(),
      supplementsApi.listIntakes({ from: dayStart.toISOString(), to: dayEnd.toISOString(), limit: 100 }),
      routinesApi.activeRuns().catch(() => ({ runs: [] }))
    ]);
    exs = a.exercises ?? [];
    rts = b.routines ?? [];
    sups = s.supplements ?? [];
    activeRuns = ar.runs ?? [];
    rebuildIntakeState(i.intakes ?? []);
    pending = await pendingWrites();
    if (pending > 0 && navigator.onLine) flushOfflineQueue();
    loading = false;
  });

  function rebuildIntakeState(intakes: SupplementIntake[]) {
    const latest = new Map<string, SupplementIntake>();
    for (const intake of intakes) {
      const cur = latest.get(intake.supplementId);
      if (!cur || new Date(intake.takenAt) > new Date(cur.takenAt)) latest.set(intake.supplementId, intake);
    }
    const next = new Map<string, IntakeStatus>();
    for (const [supId, intake] of latest) next.set(supId, intake.status);
    intakeState = next;
  }

  async function markIntake(s: Supplement, status: IntakeStatus) {
    // The service worker queues this offline and replays it on reconnect.
    try {
      const { intake } = await supplementsApi.logIntake(s.id, status);
      const next = new Map(intakeState);
      next.set(s.id, intake.status);
      intakeState = next;
    } catch {
      // Surface nothing loud — the card state just doesn't move; retry-able.
    }
  }

  async function recount() {
    pending = await pendingWrites();
  }

  function greeting(): string {
    const h = new Date().getHours();
    if (h < 5) return 'Late night';
    if (h < 12) return 'Good morning';
    if (h < 17) return 'Good afternoon';
    if (h < 21) return 'Good evening';
    return 'Good night';
  }

  $: firstName = $authStore.user?.name?.split(' ')[0] ?? '';

  // --- Active routine run (jump back in) ---
  $: activeRun = activeRuns[0] ?? null;
  // What's next: the checkpoint's cursor → routine item → exercise; the
  // checkpoint's per-item counts give the set number.
  $: activeRunNext = (() => {
    const ar = activeRun;
    if (!ar?.run?.checkpoint || !ar.run.routineId) return null;
    const rt = rts.find((r) => r.id === ar.run.routineId);
    const cp = ar.run.checkpoint;
    const item = rt?.items[cp.cursor];
    const ex = item ? exs.find((e) => e.id === item.exerciseId) : null;
    const state = cp.items?.[cp.cursor];
    const setIdx = state ? state.setsDone + 1 : 1;
    const setTot = state?.totalSets ?? 1;
    return { name: ex?.name ?? 'Next exercise', setIdx, setTot };
  })();

  async function endActiveRun(ar: ActiveRoutineRun) {
    if (!confirm(`End ${ar.routineName} without finishing? Progress so far stays logged.`)) return;
    await routinesApi.endRun(ar.run.id).catch(() => {});
    activeRuns = activeRuns.filter((r) => r.run.id !== ar.run.id);
  }

  // --- Today's supplements ---
  // Routine-linked supplements ride their routine's schedule; independent
  // ones use their own days. Grouped by timing for the daily checklist.
  $: today = todayDay();
  $: routinesById = new Map(rts.map((r) => [r.id, r]));
  // Scheduled today = own days hit, or any linked routine is scheduled today.
  $: scheduledToday = sups.filter((s) => {
    if (s.routineIds?.length) {
      return s.routineIds.some((rid) => routinesById.get(rid)?.days?.includes(today)) ?? false;
    }
    return s.days?.includes(today) ?? false;
  });
  const TIMING_ORDER = [
    'SUPPLEMENT_TIMING_MORNING',
    'SUPPLEMENT_TIMING_PRE_WORKOUT',
    'SUPPLEMENT_TIMING_POST_WORKOUT',
    'SUPPLEMENT_TIMING_EVENING',
    'SUPPLEMENT_TIMING_CUSTOM',
    'SUPPLEMENT_TIMING_UNSPECIFIED'
  ];
  function groupLabel(t: string): string {
    return t === 'SUPPLEMENT_TIMING_UNSPECIFIED' ? 'Anytime' : timingLabel(t as never);
  }
  $: sortedRts = [...rts].sort((a, b) => {
    const aToday = a.days?.includes(today) ? 0 : 1;
    const bToday = b.days?.includes(today) ? 0 : 1;
    if (aToday !== bToday) return aToday - bToday;
    const first = (r: (typeof rts)[number]) =>
      r.days?.length ? Math.min(...r.days.map(dayIndex)) : 99;
    if (first(a) !== first(b)) return first(a) - first(b);
    return a.name.localeCompare(b.name);
  });
</script>

<div class="app-shell">

  <h1 class="title-large">{greeting()}{firstName ? `, ${firstName}` : ''}</h1>
  <p class="subtitle">Let's get a workout in.</p>

  {#if pending > 0}
    <div class="card row" style="margin-bottom: 1rem; gap: 0.75rem;">
      <span class="icon-circle" style="color: var(--warn); background: rgba(245,158,11,0.08); border-color: rgba(245,158,11,0.25);">
        <Icon name="cloud-off" size={20} />
      </span>
      <div class="grow">
        <strong>{pending}</strong> session{pending === 1 ? '' : 's'} waiting to sync
        <div class="muted" style="font-size: 0.85rem;">Will upload when you're back online.</div>
      </div>
    </div>
  {/if}

  {#if !loading && activeRun}
    <div class="card row" style="margin-bottom: 1rem; border-color: rgba(0, 210, 168, 0.35); background: rgba(0, 210, 168, 0.06);">
      <span class="icon-circle" style="color: var(--accent); background: rgba(0, 210, 168, 0.1); border-color: rgba(0, 210, 168, 0.3);">
        <Icon name="play" size={18} />
      </span>
      <a class="row grow" href="/run/{activeRun.run.id}?routineId={activeRun.run.routineId}" style="text-decoration: none; color: inherit;">
        <div class="grow">
          <strong>{activeRun.routineName}</strong>
          <div class="muted tabular" style="font-size: 0.85rem;">
            {activeRunNext
              ? `Up next: ${activeRunNext.name} · set ${activeRunNext.setIdx} of ${activeRunNext.setTot}`
              : 'In progress — jump back in'}
          </div>
        </div>
      </a>
      <button class="ghost icon" on:click={() => endActiveRun(activeRun)} aria-label="End run" title="End run">
        <Icon name="logout" size={18} />
      </button>
    </div>
  {/if}

  {#if !loading}
    <div class="card" style="margin-bottom: 1rem;">
      <div class="row" style="margin-bottom: 0.6rem;">
        <span class="icon-circle"><Icon name="pill" size={18} /></span>
        <h3 class="grow" style="margin: 0;">Supplements</h3>
        <a class="muted" href="/supplements" style="font-size: 0.85rem;">Manage</a>
      </div>
      {#if scheduledToday.length === 0}
        <p class="muted" style="font-size: 0.85rem; margin: 0 0 0.2rem;">
          {sups.length === 0
            ? 'Nothing defined yet — creatine, vitamin D, protein…'
            : 'Nothing scheduled for today.'}
        </p>
      {:else}
        <div class="list" style="gap: 0.4rem;">
          {#each TIMING_ORDER as t}
            {#each scheduledToday.filter((s) => s.timing === t) as s (s.id)}
              <div class="row" style="padding: 0.5rem 0.6rem; background: var(--surface-2); border-radius: 10px;">
                <div class="grow">
                  <strong>{s.name}</strong>
                  <span class="muted tabular" style="font-size: 0.85rem; margin-left: 0.4rem;">
                    {s.dosage}{s.unit ? ` ${s.unit}` : ''} · {groupLabel(t)}
                  </span>
                </div>
                {#if intakeState.get(s.id) === 'INTAKE_STATUS_TAKEN'}
                  <span class="badge accent">Taken</span>
                {:else if intakeState.get(s.id) === 'INTAKE_STATUS_SKIPPED'}
                  <span class="badge" style="background: var(--surface-3); color: var(--muted);">Skipped</span>
                  <button class="ghost" style="min-height: 0; padding: 0.35rem 0.7rem;" on:click={() => markIntake(s, 'INTAKE_STATUS_TAKEN')}>Took it</button>
                {:else}
                  <button class="primary" style="min-height: 0; padding: 0.35rem 0.7rem;" on:click={() => markIntake(s, 'INTAKE_STATUS_TAKEN')}>Take</button>
                  <button class="ghost" style="min-height: 0; padding: 0.35rem 0.7rem;" on:click={() => markIntake(s, 'INTAKE_STATUS_SKIPPED')}>Skip</button>
                {/if}
              </div>
            {/each}
          {/each}
        </div>
      {/if}
    </div>
  {/if}

  <h2>Routines</h2>
  {#if loading}
    <div class="card muted">Loading…</div>
  {:else if rts.length === 0}
    <div class="empty-state card">
      <span class="icon-circle"><Icon name="list" size={32} /></span>
      <h2 style="margin-top:0;">No routines yet</h2>
      <p>Group exercises into a routine and run them back-to-back.</p>
      <a class="btn primary" href="/routines/new" style="margin-top: 0.75rem;">
        <Icon name="plus" size={18} />
        Create a routine
      </a>
    </div>
  {:else}
    <div class="list">
      {#each sortedRts as r}
        <div class="card row" style="padding: 0.75rem 1rem;">
          <a href="/routines/{r.id}" style="text-decoration: none; color: inherit;" class="row grow">
            <span class="icon-circle"><Icon name="list" size={20} /></span>
            <div class="grow">
              <strong>{r.name}</strong>
              {#if r.days?.includes(today)}<span class="badge accent" style="margin-left: 0.5rem;">Today</span>{/if}
              <div class="muted" style="font-size: 0.85rem;">
                {r.items.length} exercise{r.items.length === 1 ? '' : 's'}{routineDaysSummary(r.days)}
              </div>
            </div>
          </a>
          <a class="btn primary pill" href="/routines/{r.id}/start" style="padding: 0.55rem 1rem; min-height: 0;">
            <Icon name="play" size={14} />
            Start
          </a>
        </div>
      {/each}
    </div>
  {/if}

  <h2>Quick log</h2>
  {#if exs.length === 0}
    <div class="empty-state card">
      <span class="icon-circle"><Icon name="dumbbell" size={32} /></span>
      <h2 style="margin-top:0;">No exercises yet</h2>
      <p>Add a few exercises to start logging.</p>
      <a class="btn primary" href="/exercises/new" style="margin-top: 0.75rem;">
        <Icon name="plus" size={18} />
        Create an exercise
      </a>
    </div>
  {:else}
    <div class="list">
      {#each exs as e}
        <a class="card row tappable" href="/exercises/{e.id}/do" style="text-decoration: none; color: inherit; padding: 0.75rem 1rem;">
          <span class="icon-circle"><Icon name={kindIcon(e.kind)} size={20} /></span>
          <div class="grow">
            <strong>{e.name}</strong>
            <div class="muted tabular" style="font-size: 0.85rem;">{exerciseGoalSummary(e)}</div>
          </div>
          <span class="muted"><Icon name="chevron-right" size={20} /></span>
        </a>
      {/each}
    </div>
  {/if}
</div>
