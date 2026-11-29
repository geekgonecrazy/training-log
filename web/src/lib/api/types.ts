// TypeScript shapes matching the proto JSON serialization (camelCase, enums as strings).
// Hand-maintained; see models/habit/v1/*.proto for the source of truth.

export type ExerciseKind =
  | 'EXERCISE_KIND_UNSPECIFIED'
  | 'EXERCISE_KIND_TIMED'
  | 'EXERCISE_KIND_COUNTED'
  | 'EXERCISE_KIND_LOGGED'
  | 'EXERCISE_KIND_WEIGHTED'
  | 'EXERCISE_KIND_RUN';

export type SessionStatus =
  | 'SESSION_STATUS_UNSPECIFIED'
  | 'SESSION_STATUS_IN_PROGRESS'
  | 'SESSION_STATUS_COMPLETED'
  | 'SESSION_STATUS_SKIPPED'
  | 'SESSION_STATUS_FAILED';

export type Difficulty =
  | 'DIFFICULTY_UNSPECIFIED'
  | 'DIFFICULTY_EASY'
  | 'DIFFICULTY_MODERATE'
  | 'DIFFICULTY_HARD'
  | 'DIFFICULTY_VERY_HARD'
  | 'DIFFICULTY_FAILED';

export interface User {
  id: string;
  email: string;
  name: string;
  createdAt: string;
}

// OAuth clients (AI agents) holding tokens against the MCP endpoint.
export interface ConnectedApp {
  clientId: string;
  name: string;
  connectedAt: string;
  lastActiveAt: string;
  active: boolean;
}

export interface Machine {
  id: string;
  name: string;
  location: string;
  notes: string;
  createdAt: string;
}

export interface Exercise {
  id: string;
  name: string;
  kind: ExerciseKind;
  machineId?: string;
  goalCount?: number;            // reps per set (COUNTED, WEIGHTED)
  goalDurationSeconds?: number;  // seconds per set (TIMED, RUN)
  goalSets?: number;             // total sets per session (default 1)
  goalWeightLb?: number;         // weight in pounds (WEIGHTED only)
  goalDistanceMeters?: number;   // meters per session (RUN only; miles in the UI)
  instructions: string;
  createdAt: string;
  archivedAt?: string;
}

export interface RoutineItem {
  id: string;
  routineId: string;
  // Exactly one of exerciseId / supplementId is set — routine items are
  // ordered steps of either kind.
  exerciseId?: string;
  supplementId?: string;
  position: number;
}

// One ordered entry when creating/updating a routine.
export interface RoutineItemInput {
  exerciseId?: string;
  supplementId?: string;
}

export type DayOfWeek =
  | 'DAY_OF_WEEK_MONDAY'
  | 'DAY_OF_WEEK_TUESDAY'
  | 'DAY_OF_WEEK_WEDNESDAY'
  | 'DAY_OF_WEEK_THURSDAY'
  | 'DAY_OF_WEEK_FRIDAY'
  | 'DAY_OF_WEEK_SATURDAY'
  | 'DAY_OF_WEEK_SUNDAY';

export interface Routine {
  id: string;
  name: string;
  createdAt: string;
  archivedAt?: string;
  items: RoutineItem[];
  alternateSets: boolean;
  // Days of the week this routine is scheduled for; empty = unscheduled.
  days: DayOfWeek[];
}

// An in-progress routine run joined with its routine's name — lets a client
// discover and resume an interrupted workout.
export interface ActiveRoutineRun {
  run: RoutineRun;
  routineName: string;
}

export interface RoutineRun {
  id: string;
  routineId: string;
  startedAt: string;
  endedAt?: string;
  // Last runner checkpoint, if any. Cleared when the run ends. The service
  // worker can synthesize this offline from its queued checkpoint write.
  checkpoint?: RoutineRunCheckpoint;
  checkpointedAt?: string;
  // Overall perceived effort for the whole routine (1-10), rated at the end.
  overallRpe?: number;
}

// Snapshot of the runner's in-memory state, saved server-side so an
// interrupted run can resume (see RoutineRunCheckpoint in routine.proto).
export interface RoutineRunCheckpoint {
  // Index into the routine's items currently being presented; -1 = none.
  cursor: number;
  // Per-item progress, parallel to the routine's items.
  items: { setsDone: number; totalSets: number; skipped: boolean }[];
  // ready | running | awaiting_difficulty
  phase: string;
  // When the in-flight set started (ISO); present while running. Elapsed time
  // is recomputed as now - setStartedAt against the wall clock.
  setStartedAt?: string;
  // Last known elapsed seconds for a finished set (awaiting_difficulty).
  elapsedSeconds?: number;
  actualCount?: number;
  actualWeightLb?: number;
  note?: string;
}

export interface Session {
  id: string;
  exerciseId: string;
  routineRunId?: string;
  startedAt: string;
  endedAt?: string;
  status: SessionStatus;
  countCompleted?: number;
  countGoal?: number;
  durationSeconds?: number;
  difficulty?: Difficulty;
  notes: string;
  clientId: string;
  setIndex?: number;
  setTotal?: number;
  weightLb?: number;
  // Perceived effort: 1 (very easy) .. 10 (max effort).
  rpe?: number;
  // Reps in reserve (counted/weighted).
  rir?: number;
  // Run/walk data (meters internally; miles in the UI). Walking =
  // total − running; pace = duration / distance.
  distanceMeters?: number;
  runDistanceMeters?: number;
  runDurationSeconds?: number;
  longestRunSeconds?: number;
  avgHeartRate?: number;
  maxHeartRate?: number;
}

// Run/walk session data entry draft. Durations in minutes, distances in
// miles — display units; converted to meters/seconds when logged.
export interface RunData {
  distanceMi: number | null;
  durationMin: number | null;
  runDistanceMi: number | null;
  runDurationMin: number | null;
  longestRunMin: number | null;
  avgHr: number | null;
  maxHr: number | null;
}

// When in the day a supplement is taken; drives dashboard grouping.
export type SupplementTiming =
  | 'SUPPLEMENT_TIMING_UNSPECIFIED'
  | 'SUPPLEMENT_TIMING_MORNING'
  | 'SUPPLEMENT_TIMING_EVENING'
  | 'SUPPLEMENT_TIMING_PRE_WORKOUT'
  | 'SUPPLEMENT_TIMING_POST_WORKOUT'
  | 'SUPPLEMENT_TIMING_CUSTOM';

export type IntakeStatus =
  | 'INTAKE_STATUS_UNSPECIFIED'
  | 'INTAKE_STATUS_TAKEN'
  | 'INTAKE_STATUS_SKIPPED';

export interface Supplement {
  id: string;
  name: string;
  dosage: number;
  unit: string;
  instructions: string;
  // Days of the week to take it (ISO order); only used when independent
  // (no routine links — linked supplements ride their routines' days).
  days: DayOfWeek[];
  timing: SupplementTiming;
  customTimingLabel: string;
  // Routines this supplement is scheduled with; empty = independent.
  routineIds: string[];
  createdAt: string;
  archivedAt?: string;
}

export interface SupplementIntake {
  id: string;
  supplementId: string;
  status: IntakeStatus;
  dosage: number;
  takenAt: string;
  clientId: string;
}

// Per-supplement adherence over a report period.
export interface SupplementRollup {
  supplementId: string;
  supplementName: string;
  dosage: number;
  unit: string;
  scheduled: number;
  taken: number;
  skipped: number;
  adherencePct: number;
}

export interface ExerciseRollup {
  exerciseId: string;
  exerciseName: string;
  kind: ExerciseKind;
  sessionsTotal: number;
  sessionsCompleted: number;
  sessionsSkipped: number;
  sessionsFailed: number;
  totalCount: number;
  totalDurationSeconds: number;
  avgDifficulty: number;
  totalDistanceMeters: number;
  avgRpe: number;
}

export interface PeriodReport {
  period: string;
  rollups: ExerciseRollup[];
  supplementRollups?: SupplementRollup[];
}

export interface ProgressionSuggestion {
  exerciseId: string;
  exerciseName: string;
  kind: ExerciseKind;
  currentGoalCount?: number;
  currentGoalDurationSeconds?: number;
  currentGoalDistanceMeters?: number;
  supportingSessions: number;
  recommendation: string;
}
