import type { DayOfWeek, Exercise } from '$lib/api/types';

/** Human-readable duration: "45s", "30m", "1m 30s". Rolls over to minutes past 60s. */
export function formatDuration(secs: number): string {
  if (secs < 60) return `${Math.round(secs)}s`;
  const m = Math.floor(secs / 60);
  const s = Math.round(secs % 60);
  return s === 0 ? `${m}m` : `${m}m ${s}s`;
}

// ISO order, Monday first.
export const DAY_ORDER: DayOfWeek[] = [
  'DAY_OF_WEEK_MONDAY',
  'DAY_OF_WEEK_TUESDAY',
  'DAY_OF_WEEK_WEDNESDAY',
  'DAY_OF_WEEK_THURSDAY',
  'DAY_OF_WEEK_FRIDAY',
  'DAY_OF_WEEK_SATURDAY',
  'DAY_OF_WEEK_SUNDAY'
];

export const DAY_LABEL: Record<DayOfWeek, string> = {
  DAY_OF_WEEK_MONDAY: 'Mon',
  DAY_OF_WEEK_TUESDAY: 'Tue',
  DAY_OF_WEEK_WEDNESDAY: 'Wed',
  DAY_OF_WEEK_THURSDAY: 'Thu',
  DAY_OF_WEEK_FRIDAY: 'Fri',
  DAY_OF_WEEK_SATURDAY: 'Sat',
  DAY_OF_WEEK_SUNDAY: 'Sun'
};

/** Short labels for scheduled days, e.g. "Mon/Wed/Fri". Empty for unscheduled. */
export function routineDaysSummary(days: DayOfWeek[] | undefined): string {
  if (!days || days.length === 0) return '';
  const short = days
    .map((d) => DAY_LABEL[d])
    .filter(Boolean)
    .join('/');
  return short ? ` · ${short}` : '';
}

/** ISO index (1 = Monday … 7 = Sunday) for a DayOfWeek. */
export function dayIndex(d: DayOfWeek): number {
  return DAY_ORDER.indexOf(d) + 1;
}

/** Today as a DayOfWeek, in the device's local time. */
export function todayDay(): DayOfWeek {
  return DAY_ORDER[(new Date().getDay() + 6) % 7];
}

/** Concise summary like "3 × 20 reps", "3 × 30s", "3 × 8 @ 135 lb", or "Log only". */
export function exerciseGoalSummary(e: Exercise): string {
  const sets = e.goalSets && e.goalSets > 0 ? e.goalSets : 1;
  const setsPrefix = sets > 1 ? `${sets} × ` : '';

  switch (e.kind) {
    case 'EXERCISE_KIND_TIMED':
      return e.goalDurationSeconds ? `${setsPrefix}${formatDuration(e.goalDurationSeconds)}` : 'Timed';
    case 'EXERCISE_KIND_COUNTED':
      return e.goalCount ? `${setsPrefix}${e.goalCount} reps` : 'Reps';
    case 'EXERCISE_KIND_WEIGHTED': {
      const reps = e.goalCount ? `${e.goalCount}` : '?';
      const weight = e.goalWeightLb ? ` @ ${e.goalWeightLb} lb` : '';
      return `${setsPrefix}${reps}${weight}`;
    }
    case 'EXERCISE_KIND_LOGGED':
      return 'Log only';
    default:
      return '';
  }
}

export function kindIcon(k: string) {
  switch (k) {
    case 'EXERCISE_KIND_TIMED': return 'timer';
    case 'EXERCISE_KIND_COUNTED': return 'dumbbell';
    case 'EXERCISE_KIND_LOGGED': return 'check';
    case 'EXERCISE_KIND_WEIGHTED': return 'dumbbell-fill';
    default: return 'dumbbell';
  }
}
