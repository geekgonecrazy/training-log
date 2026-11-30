<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { exercises as exApi, routines, machines as machinesApi, sessions, supplements as supplementsApi } from '$lib/api/endpoints';
  import type { Exercise, Routine, Machine, Difficulty, RoutineRunCheckpoint, Supplement, SupplementIntake, IntakeStatus } from '$lib/api/types';
  import { nextItem, previousItem, type ItemRunState, type RunMode } from '$lib/runner/state';
  import { cues, unlockAudio } from '$lib/audio/cues';
  import { acquireWakeLock } from '$lib/util/wakelock';
  import { startSetTimer, type SetTimer } from '$lib/util/setTimer';
  import { flushOfflineQueue } from '$lib/api/offline';
  import { uuid } from '$lib/util/uuid';
  import DifficultyButtons from '$lib/components/DifficultyButtons.svelte';
  import RepsStepper from '$lib/components/RepsStepper.svelte';
  import RpePicker from '$lib/components/RpePicker.svelte';
  import RunDataForm from '$lib/components/RunDataForm.svelte';
  import type { RunData } from '$lib/api/types';
  import Icon from '$lib/components/Icon.svelte';
  import { METERS_PER_MILE, formatMiles, timingLabel } from '$lib/util/format';

  let runId: string;
  let routineId: string;
  let routine: Routine | null = null;
  let exercisesById: Map<string, Exercise> = new Map();
  let machinesById: Map<string, Machine> = new Map();

  // Per-item run state. Set progress is preserved across skips.
  let itemStates: ItemRunState[] = [];
  let cursor = -1;
  let mode: RunMode = 'sequential';

  let phase: 'ready' | 'running' | 'awaiting_difficulty' | 'done' = 'ready';

  // Set-level tracking (the set we're presenting now)
  let elapsedSec = 0;
  let timer: SetTimer | null = null;
  let setStartedAt = 0;
  let actualCount = 0;
  let actualWeight: number | null = null;
  let note = '';
  // Perceived effort (optional) + reps in reserve (counted/weighted).
  let rpe: number | null = null;
  let rir: number | null = null;
  // Run/walk data (EXERCISE_KIND_RUN).
  let runData: RunData = {
    distanceMi: null,
    durationMin: null,
    runDistanceMi: null,
    runDurationMin: null,
    longestRunMin: null,
    avgHr: null,
    maxHr: null
  };
  let loading = true;
  let wakeLock: { release(): Promise<void> } | null = null;
  let runEnded = false;
  // Overall routine effort, rated on the done screen.
  let overallRpe: number | null = null;

  // Routine supplements appear as ordered steps in the run (Take/Skip when
  // the runner reaches them). Intake state (per supplement, today) keeps
  // prompts deduped with the dashboard — one mark per supplement per day.
  let suppsById: Map<string, Supplement> = new Map();
  let intakeState: Map<string, IntakeStatus> = new Map();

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
    try {
      const { intake } = await supplementsApi.logIntake(s.id, status);
      const next = new Map(intakeState);
      next.set(s.id, intake.status);
      intakeState = next;
    } catch {
      // State just doesn't move; retry-able.
    }
  }

  function supplementIntakeParams() {
    const dayStart = new Date();
    dayStart.setHours(0, 0, 0, 0);
    const dayEnd = new Date(dayStart);
    dayEnd.setDate(dayStart.getDate() + 1);
    return { from: dayStart.toISOString(), to: dayEnd.toISOString(), limit: 100 };
  }

  // Supplement steps: Take/Skip logs the intake (deduped per day) and
  // advances the run.
  async function takeSupplementStep() {
    const sup = currentItemSupplement;
    if (!sup || !currentItemState) return;
    await markIntake(sup, 'INTAKE_STATUS_TAKEN');
    itemStates[cursor].setsDone += 1;
    itemStates[cursor].skipped = false;
    itemStates = [...itemStates];
    advance(cursor);
  }

  async function skipSupplementStep() {
    const sup = currentItemSupplement;
    if (!sup || !currentItemState) return;
    if (intakeState.get(sup.id) === undefined) {
      await markIntake(sup, 'INTAKE_STATUS_SKIPPED');
    }
    itemStates[cursor].skipped = true;
    itemStates = [...itemStates];
    advance(cursor);
  }

  // For a supplement already marked today — just move on.
  function advanceSupplementStep() {
    if (!currentItemState) return;
    itemStates[cursor].setsDone += 1;
    itemStates[cursor].skipped = false;
    itemStates = [...itemStates];
    advance(cursor);
  }

  $: current = cursor >= 0 ? routine?.items[cursor] : null;
  $: currentEx = current?.exerciseId ? exercisesById.get(current.exerciseId) : null;
  // Supplement items are Take/Skip steps in the run, not exercises.
  $: currentItemSupplement = current?.supplementId ? suppsById.get(current.supplementId) : null;
  $: currentMachine = currentEx?.machineId ? machinesById.get(currentEx.machineId) : null;
  $: currentItemState = cursor >= 0 ? itemStates[cursor] : null;
  // The set we're about to do = (sets already done) + 1.
  $: currentSetIndex = currentItemState ? currentItemState.setsDone + 1 : 1;
  $: totalSets = currentItemState?.totalSets ?? 1;

  onMount(async () => {
    runId = $page.params.runId;
    routineId = $page.url.searchParams.get('routineId') ?? '';
    if (!routineId) { await goto('/'); return; }

    const [r, ex, m, s, i] = await Promise.all([
      routines.get(routineId),
      exApi.list(),
      machinesApi.list(),
      supplementsApi.list(),
      supplementsApi.listIntakes(supplementIntakeParams())
    ]);
    routine = r.routine;
    exercisesById = new Map((ex.exercises ?? []).map((e) => [e.id, e]));
    machinesById = new Map((m.machines ?? []).map((x) => [x.id, x]));
    suppsById = new Map((s.supplements ?? []).map((sup) => [sup.id, sup]));
    rebuildIntakeState(i.intakes ?? []);
    mode = routine.alternateSets ? 'alternating' : 'sequential';

    itemStates = routine.items.map((it) => {
      const eItem = it.exerciseId ? exercisesById.get(it.exerciseId) : undefined;
      return {
        setsDone: 0,
        totalSets: eItem?.goalSets && eItem.goalSets > 0 ? eItem.goalSets : 1,
        skipped: false
      };
    });

    // Poke the service worker to replay anything queued while offline.
    flushOfflineQueue();

    // Recover an interrupted run from the server's checkpoint (the service
    // worker synthesizes this response from its queued copy when offline).
    try {
      const rr = await routines.getRun(runId);
      if (rr.run?.endedAt) {
        phase = 'done';
      } else if (rr.run?.checkpoint && rr.run.checkpoint.items?.length === routine.items.length) {
        restoreCheckpoint(rr.run.checkpoint);
      } else {
        advance(-1);
      }
    } catch {
      advance(-1); // offline with nothing queued, or run fetch failed — start fresh
    }
    loading = false;
  });

  onDestroy(() => {
    timer?.stop();
    timer = null;
    if (cpTimer) clearTimeout(cpTimer);
    void wakeLock?.release();
    wakeLock = null;
  });

  function presentCursor(i: number) {
    cursor = i;
    if (cursor >= 0 && itemStates[cursor].skipped) {
      // Visiting un-skips so the badge clears.
      itemStates[cursor].skipped = false;
      itemStates = [...itemStates];
    }
    actualWeight = currentEx?.goalWeightLb ?? null;
    actualCount = 0;
    elapsedSec = 0;
    note = '';
    rpe = null;
    rir = null;
    runData = {
      distanceMi: null,
      durationMin: null,
      runDistanceMi: null,
      runDurationMin: null,
      longestRunMin: null,
      avgHr: null,
      maxHr: null
    };
    phase = 'ready';
  }

  function advance(fromCursor: number) {
    const next = nextItem(itemStates, fromCursor, mode);
    if (next === -1) {
      phase = 'done';
    } else {
      presentCursor(next);
    }
  }

  // --- Server-side checkpointing ---
  // Snapshot runner state to the backend at every transition so an OS webview
  // kill (iOS kills standalone PWAs freely) can be recovered: on load we GET
  // the run and resume from the checkpoint — including the in-flight set's
  // start time, so elapsed is computed against the wall clock (now -
  // setStartedAt) and a timed set that reached its goal while we were dead
  // lands on the difficulty screen. The service worker queues the POST
  // offline and replays it on reconnect.

  let cpTimer: ReturnType<typeof setTimeout> | null = null;

  function buildCheckpoint(): RoutineRunCheckpoint {
    return {
      cursor,
      items: itemStates.map((s) => ({ setsDone: s.setsDone, totalSets: s.totalSets, skipped: s.skipped })),
      phase,
      setStartedAt: phase === 'running' && setStartedAt ? new Date(setStartedAt).toISOString() : undefined,
      elapsedSeconds: elapsedSec,
      actualCount,
      actualWeightLb: actualWeight ?? undefined,
      note
    };
  }

  function sendCheckpoint() {
    if (!runId || runEnded || loading || phase === 'done') return;
    void routines.checkpointRun(runId, buildCheckpoint()).catch(() => {
      // Network is down — the service worker queued it; nothing else to do.
    });
  }

  function scheduleCheckpoint() {
    if (cpTimer) clearTimeout(cpTimer);
    cpTimer = setTimeout(() => { cpTimer = null; sendCheckpoint(); }, 500);
  }

  // Re-checkpoint on any runner-state change. elapsedSec is deliberately not
  // a dependency: the checkpoint stores setStartedAt instead, and elapsed is
  // recomputed from the wall clock on restore.
  $: checkpointDeps = [cursor, itemStates, phase, setStartedAt, actualCount, actualWeight, note];
  $: if (!loading && runId && phase !== 'done' && checkpointDeps) scheduleCheckpoint();

  function restoreCheckpoint(cp: RoutineRunCheckpoint) {
    if (!routine) return;
    itemStates = cp.items.map((s) => ({
      setsDone: s.setsDone ?? 0,
      totalSets: s.totalSets ?? 1,
      skipped: !!s.skipped
    }));
    if (cp.cursor < 0 || cp.cursor >= routine.items.length) {
      advance(-1);
      return;
    }
    presentCursor(cp.cursor); // also un-skips the item if it was skipped

    // Read the exercise directly — reactive `currentEx` is stale until the
    // next update cycle.
    const ex = exercisesById.get(routine.items[cp.cursor].exerciseId ?? '') ?? null;

    switch (cp.phase) {
      case 'running': {
        const startMs = cp.setStartedAt ? Date.parse(cp.setStartedAt) : 0;
        if (!startMs) { phase = 'ready'; return; }
        setStartedAt = startMs;
        elapsedSec = Math.max(0, Math.floor((Date.now() - startMs) / 1000));
        const goal = ex?.kind === 'EXERCISE_KIND_TIMED' ? (ex.goalDurationSeconds ?? null) : null;
        if (goal && elapsedSec >= goal) {
          // The set reached its goal while we were gone — go straight to the
          // difficulty screen with the true (wall-clock) hold time.
          cues.end();
          actualCount = ex?.goalCount ?? 0;
          phase = 'awaiting_difficulty';
        } else {
          phase = 'running';
          startTimerFor(ex);
        }
        return;
      }
      case 'awaiting_difficulty':
        elapsedSec = cp.elapsedSeconds ?? 0;
        actualCount = cp.actualCount ?? ex?.goalCount ?? 0;
        actualWeight = cp.actualWeightLb ?? ex?.goalWeightLb ?? null;
        note = cp.note ?? '';
        phase = 'awaiting_difficulty';
        return;
      default:
        phase = 'ready';
    }
  }

  function startSet() {
    unlockAudio();
    if (!currentEx) return;
    setStartedAt = Date.now();
    elapsedSec = 0;
    phase = 'running';
    cues.start();
    startTimerFor(currentEx);
  }

  // Shared by fresh starts and resumed-from-checkpoint runs: the timer ticks
  // off the wall clock (see setTimer.ts) and re-checks on wake, so it picks
  // up exactly where the checkpoint left off.
  function startTimerFor(ex: Exercise | null) {
    const goal = ex?.kind === 'EXERCISE_KIND_TIMED' ? (ex.goalDurationSeconds ?? null) : null;
    if (!wakeLock) wakeLock = acquireWakeLock();
    timer = startSetTimer(
      goal,
      (sec) => { elapsedSec = sec; },
      () => finishSet()
    );
  }

  function finishSet() {
    if (timer) {
      // Sync from the wall clock so the logged duration is exact even if the
      // last tick is up to 100ms stale.
      elapsedSec = timer.elapsedSec();
      timer.stop();
      timer = null;
    }
    cues.end();
    void wakeLock?.release();
    wakeLock = null;
    // Pre-fill with the goal so a misclick on difficulty defaults to "completed
    // all reps" instead of zero. User can step down if they did fewer.
    actualCount = currentEx?.goalCount ?? 0;
    // For runs, the timer (phone carried) prefills the editable duration.
    if (currentEx?.kind === 'EXERCISE_KIND_RUN') {
      runData.durationMin = Math.round((elapsedSec / 60) * 10) / 10;
    }
    phase = 'awaiting_difficulty';
  }

  async function logCurrentSet(opts: { difficulty: Difficulty }) {
    if (!current || !currentEx || !currentItemState) return;
    const status: 'COMPLETED' | 'FAILED' = opts.difficulty === 'DIFFICULTY_FAILED' ? 'FAILED' : 'COMPLETED';
    const setIdx = currentSetIndex;
    const setTot = totalSets;

    // The service worker queues this offline and replays it on reconnect.
    await sessions.log({
      clientId: uuid(),
      exerciseId: currentEx.id,
      routineRunId: runId,
      startedAt: new Date(setStartedAt || Date.now()).toISOString(),
      endedAt: new Date().toISOString(),
      status: `SESSION_STATUS_${status}` as any,
      countCompleted:
        (currentEx.kind === 'EXERCISE_KIND_COUNTED' || currentEx.kind === 'EXERCISE_KIND_WEIGHTED')
          ? actualCount : undefined,
      countGoal: (currentEx.kind === 'EXERCISE_KIND_COUNTED' || currentEx.kind === 'EXERCISE_KIND_WEIGHTED')
        ? currentEx.goalCount : undefined,
      durationSeconds: currentEx.kind === 'EXERCISE_KIND_TIMED' ? elapsedSec
        : currentEx.kind === 'EXERCISE_KIND_RUN' && runData.durationMin != null
          ? Math.round(runData.durationMin * 60) : undefined,
      weightLb: currentEx.kind === 'EXERCISE_KIND_WEIGHTED' && actualWeight !== null ? actualWeight : undefined,
      rpe: rpe ?? undefined,
      rir: (currentEx.kind === 'EXERCISE_KIND_COUNTED' || currentEx.kind === 'EXERCISE_KIND_WEIGHTED') && rir !== null
        ? rir : undefined,
      distanceMeters: currentEx.kind === 'EXERCISE_KIND_RUN' && runData.distanceMi != null
        ? Math.round(runData.distanceMi * METERS_PER_MILE) : undefined,
      runDistanceMeters: currentEx.kind === 'EXERCISE_KIND_RUN' && runData.runDistanceMi != null
        ? Math.round(runData.runDistanceMi * METERS_PER_MILE) : undefined,
      runDurationSeconds: currentEx.kind === 'EXERCISE_KIND_RUN' && runData.runDurationMin != null
        ? Math.round(runData.runDurationMin * 60) : undefined,
      longestRunSeconds: currentEx.kind === 'EXERCISE_KIND_RUN' && runData.longestRunMin != null
        ? Math.round(runData.longestRunMin * 60) : undefined,
      avgHeartRate: currentEx.kind === 'EXERCISE_KIND_RUN' && runData.avgHr != null ? runData.avgHr : undefined,
      maxHeartRate: currentEx.kind === 'EXERCISE_KIND_RUN' && runData.maxHr != null ? runData.maxHr : undefined,
      setIndex: setTot > 1 ? setIdx : undefined,
      setTotal: setTot > 1 ? setTot : undefined,
      difficulty: opts.difficulty,
      notes: note
    });

    // Bump set progress; this is durable as soon as the session is logged.
    itemStates[cursor].setsDone += 1;
    itemStates[cursor].skipped = false;
    itemStates = [...itemStates];
    advance(cursor);
  }

  function skipItem() {
    if (cursor < 0) return;
    itemStates[cursor].skipped = true;
    itemStates = [...itemStates];
    advance(cursor);
  }

  function previous() {
    const prev = previousItem(itemStates, cursor);
    if (prev !== -1) presentCursor(prev);
  }

  // Leave the runner WITHOUT ending the run — the checkpoint on the server
  // keeps it resumable from the home page's active-run card.
  function leaveRun() {
    runEnded = true;
    if (cpTimer) { clearTimeout(cpTimer); cpTimer = null; }
    goto('/');
  }

  async function endRunFromHeader() {
    if (!confirm('End this routine run? Logged sets stay, but the run can\'t be resumed.')) return;
    await endRun();
  }

  async function endRun() {
    runEnded = true;
    if (cpTimer) { clearTimeout(cpTimer); cpTimer = null; }
    try { await routines.endRun(runId, overallRpe ?? undefined); } catch {}
    goto('/');
  }

  function chooseDifficulty(d: Difficulty) {
    void logCurrentSet({ difficulty: d });
  }

  function logged() {
    void logCurrentSet({ difficulty: 'DIFFICULTY_MODERATE' });
  }

  function fmt(secs: number) {
    const m = Math.floor(secs / 60);
    const s = secs % 60;
    return `${m}:${s.toString().padStart(2, '0')}`;
  }
</script>

<div class="run-shell">
  {#if loading}
    <p class="muted">Loading…</p>
  {:else if phase === 'done'}
    <div class="run-body">
      <span class="icon-circle big" style="color: var(--accent); background: rgba(0, 210, 168, 0.08); border-color: rgba(0, 210, 168, 0.25);">
        <Icon name="check" size={40} />
      </span>
      <h1 style="font-size: 2rem;">Routine complete</h1>
      <p class="muted">Nice work.</p>
      <div class="field" style="text-align: center; margin-top: 1rem;">
        <div class="field-label">Overall effort (RPE)</div>
        <RpePicker bind:value={overallRpe} />
      </div>
    </div>
    <button class="primary big" on:click={endRun}>Finish</button>
  {:else if current && currentItemState}
    <div class="run-header">
      <button class="ghost icon" on:click={leaveRun} aria-label="Back — run stays active" title="Back — run stays active">
        <Icon name="chevron-left" size={20} />
      </button>
      <span class="muted tabular" style="margin-left: 0.25rem;">{cursor + 1} / {routine?.items.length}</span>
      {#if mode === 'alternating'}
        <span class="badge accent" style="margin-left: 0.5rem;">Circuit</span>
      {/if}
      <div class="grow"></div>
      <button class="ghost icon" on:click={endRunFromHeader} aria-label="End routine" title="End routine" style="color: var(--bad);">
        <Icon name="logout" size={20} />
      </button>
    </div>

    <div style="margin-bottom: 1rem;">
      <h1 class="run-title">{currentItemSupplement?.name ?? currentEx?.name ?? ''}</h1>
      {#if currentMachine}
        <div class="row" style="margin-top: 0.4rem; gap: 0.5rem;">
          <span class="badge accent"><Icon name="cog" size={12} /> {currentMachine.name}</span>
          {#if currentMachine.location}
            <span class="muted" style="font-size: 0.85rem;">{currentMachine.location}</span>
          {/if}
        </div>
      {/if}
      {#if totalSets > 1}
        <div class="set-pills">
          {#each Array(totalSets) as _, i}
            <span class="set-pill"
                  class:done={i < currentItemState.setsDone}
                  class:active={i === currentItemState.setsDone}>{i + 1}</span>
          {/each}
          <span class="muted" style="margin-left: 0.5rem; font-size: 0.85rem;">
            Set {currentSetIndex} of {totalSets}
          </span>
        </div>
      {/if}
      {#if currentEx?.instructions}
        <p class="muted" style="margin-top: 0.5rem;">{currentEx.instructions}</p>
      {/if}
    </div>

    {#if phase === 'ready' && currentItemSupplement}
      <div class="run-body">
        <span class="icon-circle big" style="color: var(--accent); background: rgba(0, 210, 168, 0.08); border-color: rgba(0, 210, 168, 0.25);">
          <Icon name="pill" size={28} />
        </span>
        <div class="big-number tabular">
          {currentItemSupplement.dosage}<span class="muted" style="font-size: 0.4em;">{currentItemSupplement.unit ? ` ${currentItemSupplement.unit}` : ''}</span>
        </div>
        <p class="muted">
          Supplement{timingLabel(currentItemSupplement.timing, currentItemSupplement.customTimingLabel) ? ` · ${timingLabel(currentItemSupplement.timing, currentItemSupplement.customTimingLabel)}` : ''}
        </p>
        {#if currentItemSupplement.instructions}
          <p class="muted" style="font-size: 0.9rem;">{currentItemSupplement.instructions}</p>
        {/if}
        {#if intakeState.get(currentItemSupplement.id) === 'INTAKE_STATUS_TAKEN'}
          <span class="badge accent">Already taken today</span>
        {:else if intakeState.get(currentItemSupplement.id) === 'INTAKE_STATUS_SKIPPED'}
          <span class="badge" style="background: var(--surface-3); color: var(--muted);">Skipped earlier today</span>
        {/if}
      </div>
      <div class="run-actions">
        {#if intakeState.get(currentItemSupplement.id) === 'INTAKE_STATUS_TAKEN'}
          <button class="primary big" on:click={advanceSupplementStep}>
            <Icon name="check" size={20} /> Next
          </button>
        {:else if intakeState.get(currentItemSupplement.id) === 'INTAKE_STATUS_SKIPPED'}
          <button class="primary big" on:click={takeSupplementStep}>
            <Icon name="pill" size={20} /> Took it after all
          </button>
        {:else}
          <button class="primary big" on:click={takeSupplementStep}>
            <Icon name="check" size={20} /> Take
          </button>
          <button class="ghost big" on:click={skipSupplementStep}>Skip</button>
        {/if}
        <div class="row">
          <button class="ghost" on:click={previous} disabled={previousItem(itemStates, cursor) === -1}>
            <Icon name="chevron-left" size={18} /> Previous
          </button>
        </div>
      </div>

    {:else if phase === 'ready' && currentEx}
      <div class="run-body">
        {#if currentEx.kind === 'EXERCISE_KIND_TIMED' && currentEx.goalDurationSeconds}
          <div class="big-number tabular">{fmt(currentEx.goalDurationSeconds)}</div>
          <p class="muted">Goal duration</p>
        {:else if currentEx.kind === 'EXERCISE_KIND_RUN' && (currentEx.goalDistanceMeters || currentEx.goalDurationSeconds)}
          <div class="big-number tabular">
            {#if currentEx.goalDistanceMeters}{formatMiles(currentEx.goalDistanceMeters)}{/if}
          </div>
          <p class="muted">Run/walk goal{currentEx.goalDurationSeconds ? ` · up to ${fmt(currentEx.goalDurationSeconds)}` : ''}</p>
        {:else if currentEx.kind === 'EXERCISE_KIND_COUNTED' && currentEx.goalCount}
          <div class="big-number">{currentEx.goalCount}</div>
          <p class="muted">Goal reps</p>
        {:else if currentEx.kind === 'EXERCISE_KIND_WEIGHTED'}
          <div class="big-number tabular">
            {currentEx.goalCount ?? '?'}<span class="muted" style="font-size: 0.45em;"> reps</span>
          </div>
          {#if currentEx.goalWeightLb}
            <p class="muted tabular" style="font-size: 1.1rem;">{currentEx.goalWeightLb} lb</p>
          {/if}
        {:else if currentEx.kind === 'EXERCISE_KIND_LOGGED'}
          <p>Mark this as done when complete.</p>
        {/if}
      </div>
      <div class="run-actions">
        {#if currentEx.kind === 'EXERCISE_KIND_LOGGED'}
          <button class="primary big" on:click={logged}>
            <Icon name="check" size={20} /> Done
          </button>
        {:else}
          <button class="primary big" on:click={startSet}>
            <Icon name="play" size={18} /> Start set {currentSetIndex}
          </button>
        {/if}
        <div class="row">
          <button class="ghost" on:click={previous} disabled={previousItem(itemStates, cursor) === -1}>
            <Icon name="chevron-left" size={18} /> Previous
          </button>
          <button class="ghost grow" on:click={skipItem}>Skip exercise</button>
        </div>
      </div>

    {:else if phase === 'running' && !currentItemSupplement && currentEx}
      <div class="run-body">
        <div class="big-number tabular">{fmt(elapsedSec)}</div>
        {#if currentEx.kind === 'EXERCISE_KIND_TIMED' && currentEx.goalDurationSeconds}
          <p class="muted tabular">/ {fmt(currentEx.goalDurationSeconds)}</p>
        {:else if currentEx.kind === 'EXERCISE_KIND_COUNTED' && currentEx.goalCount}
          <p class="muted">{currentEx.goalCount} reps</p>
        {:else if currentEx.kind === 'EXERCISE_KIND_WEIGHTED'}
          <p class="muted">
            {#if currentEx.goalCount}{currentEx.goalCount} reps{/if}
            {#if currentEx.goalWeightLb} @ {currentEx.goalWeightLb} lb{/if}
          </p>
        {:else}
          <p class="muted">elapsed</p>
        {/if}
      </div>
      <div class="run-actions">
        <button class="primary big" on:click={finishSet}>Done</button>
      </div>

    {:else if phase === 'awaiting_difficulty' && !currentItemSupplement && currentEx}
      <div class="run-body" style="align-items: stretch; text-align: left;">
        {#if currentEx.kind === 'EXERCISE_KIND_RUN'}
          <div class="field">
            <div class="field-label">Run data</div>
            <RunDataForm bind:data={runData} />
          </div>
        {:else if currentEx.kind === 'EXERCISE_KIND_COUNTED' || currentEx.kind === 'EXERCISE_KIND_WEIGHTED'}
          <div class="field" style="text-align: center;">
            <label style="text-align: left;">Reps completed</label>
            <RepsStepper bind:value={actualCount} goal={currentEx.goalCount ?? null} />
          </div>
        {:else if currentEx.kind === 'EXERCISE_KIND_TIMED'}
          <div class="field">
            <label>Held for</label>
            <div class="big-number tabular" style="font-size: 2.5rem;">{fmt(elapsedSec)}</div>
          </div>
        {/if}
        {#if currentEx.kind === 'EXERCISE_KIND_WEIGHTED'}
          <div class="field">
            <label>Weight (lb)</label>
            <input type="number" min="0" step="0.5" bind:value={actualWeight} />
          </div>
        {/if}
        {#if currentEx.kind === 'EXERCISE_KIND_COUNTED' || currentEx.kind === 'EXERCISE_KIND_WEIGHTED'}
          <div class="field">
            <label>Reps in reserve (optional)</label>
            <input type="number" min="0" max="20" bind:value={rir} placeholder="—" />
          </div>
        {/if}
        <div class="field">
          <label>Notes (optional)</label>
          <input bind:value={note} placeholder="Felt strong / form check / etc." />
        </div>
        <div class="field" style="text-align: center;">
          <div class="field-label">Effort (RPE)</div>
          <RpePicker bind:value={rpe} />
        </div>
        <p style="margin: 1rem 0 0.5rem;">How hard was it?</p>
        <DifficultyButtons onChoose={chooseDifficulty} />
      </div>
    {:else}
      <div class="run-body">
        <p class="muted">This item is no longer available.</p>
      </div>
      <div class="run-actions">
        <button class="ghost big" on:click={skipItem}>
          <Icon name="chevron-right" size={20} /> Skip
        </button>
      </div>
    {/if}
  {/if}
</div>

<style>
  .run-header {
    display: flex;
    align-items: center;
    margin-bottom: 1rem;
  }
  .run-title {
    font-size: 2rem;
    font-weight: 800;
    letter-spacing: -0.025em;
    margin: 0;
    line-height: 1.1;
  }
  .run-body {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    padding: 1rem 0;
  }
  .run-actions { display: flex; flex-direction: column; gap: 0.5rem; }
  .big-number {
    font-size: 5.5rem;
    font-weight: 800;
    line-height: 1;
    letter-spacing: -0.03em;
  }
  button.big { padding: 1.1rem; font-size: 1.1rem; font-weight: 700; }
  .icon-circle.big { width: 80px; height: 80px; border-radius: 28px; margin-bottom: 1rem; }
  .icon-circle.big :global(svg) { width: 40px; height: 40px; }

  .set-pills { display: flex; align-items: center; gap: 6px; margin-top: 0.75rem; flex-wrap: wrap; }
  .set-pill {
    width: 28px; height: 28px; border-radius: 8px;
    display: inline-flex; align-items: center; justify-content: center;
    font-size: 0.85rem; font-weight: 700;
    background: var(--surface-2); border: 1px solid var(--hairline);
    color: var(--muted);
  }
  .set-pill.done {
    background: rgba(0, 210, 168, 0.12);
    border-color: rgba(0, 210, 168, 0.3);
    color: var(--accent);
  }
  .set-pill.active {
    background: var(--accent);
    border-color: var(--accent);
    color: #071a16;
  }
</style>
