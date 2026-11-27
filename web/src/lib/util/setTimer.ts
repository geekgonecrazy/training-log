// Set clock that keeps working when the display falls asleep. Browsers suspend
// setInterval while the page is hidden (iOS standalone PWAs freeze the entire
// webview), so any logic that only runs inside the tick stops: the counter
// freezes and a timed set finishes late. We can't run JS while suspended, but
// elapsed time is always recomputed from the wall clock, and we re-check it the
// instant the page becomes visible again. That way the counter catches up on
// wake and timed sets finish as soon as the screen does.
//
// Usage:
//   const timer = startSetTimer(goalSeconds, (sec) => {...}, () => {...});
//   timer.elapsedSec();  // exact elapsed seconds, wall-clock based
//   timer.stop();        // idempotent

export interface SetTimer {
  /** Seconds elapsed since start, recomputed from the wall clock. */
  elapsedSec(): number;
  /** Stop ticking. Safe to call more than once. */
  stop(): void;
}

/**
 * @param goalSeconds Auto-finish threshold; null/0 disables auto-finish.
 * @param onTick      Called with elapsed seconds on every tick and on wake.
 * @param onTimeout   Called once when elapsed reaches the goal.
 */
export function startSetTimer(
  goalSeconds: number | null,
  onTick: (elapsedSec: number) => void,
  onTimeout: (elapsedSec: number) => void
): SetTimer {
  const goal = goalSeconds && goalSeconds > 0 ? goalSeconds : null;
  const startedAt = Date.now();
  let handle: number | null = null;
  let stopped = false;

  function elapsed() {
    return Math.floor((Date.now() - startedAt) / 1000);
  }

  function check() {
    if (stopped) return;
    const sec = elapsed();
    onTick(sec);
    if (goal !== null && sec >= goal) {
      stop();
      onTimeout(sec);
    }
  }

  // Fires when the screen wakes / the tab is shown again — the first chance
  // we get to catch up after the browser suspended our interval.
  function onVisible() {
    if (document.visibilityState === 'visible') check();
  }

  handle = window.setInterval(check, 100) as unknown as number;
  document.addEventListener('visibilitychange', onVisible);

  return {
    elapsedSec: elapsed,
    stop() {
      if (stopped) return;
      stopped = true;
      if (handle !== null) clearInterval(handle);
      document.removeEventListener('visibilitychange', onVisible);
    }
  };
}
