import { api } from './client';
import { uuid } from '$lib/util/uuid';
import type {
  ConnectedApp,
  DayOfWeek,
  Exercise,
  ExerciseKind,
  IntakeStatus,
  Machine,
  PeriodReport,
  Routine,
  RoutineItemInput,
  RoutineRun,
  RoutineRunCheckpoint,
  Session,
  SessionStatus,
  Supplement,
  SupplementIntake,
  SupplementTiming,
  ActiveRoutineRun,
  Difficulty,
  User
} from './types';

// --- Auth ---

export const auth = {
  register: (email: string, password: string, name: string) =>
    api<{ user: User }>('/v1/auth/register', { method: 'POST', body: { email, password, name } }),
  login: (email: string, password: string, rememberMe: boolean) =>
    api<{ user: User }>('/v1/auth/login', {
      method: 'POST',
      body: { email, password, rememberMe },
      skipAuthRefresh: true
    }),
  logout: () => api<{}>('/v1/auth/logout', { method: 'POST', body: {} }),
  me: () => api<{ user: User }>('/v1/auth/me', { skipAuthRefresh: false }),
  connectedApps: () => api<{ apps?: ConnectedApp[] }>('/v1/auth/connected-apps'),
  revokeApp: (clientId: string) =>
    api<{}>(`/v1/auth/connected-apps/${encodeURIComponent(clientId)}:revoke`, { method: 'POST', body: { clientId } }),
  updateMe: (name: string, email: string) =>
    api<{ user: User }>('/v1/auth/me', { method: 'PUT', body: { name, email } }),
  changePassword: (currentPassword: string, newPassword: string) =>
    api<{}>('/v1/auth/password:change', { method: 'POST', body: { currentPassword, newPassword } }),
  revokeAllSessions: () => api<{}>('/v1/auth/sessions:revoke-all', { method: 'POST', body: {} })
};

// --- Machines ---

export const machines = {
  list: () => api<{ machines?: Machine[] }>('/v1/machines'),
  get: (id: string) => api<{ machine: Machine }>(`/v1/machines/${id}`),
  create: (m: Pick<Machine, 'name' | 'location' | 'notes'>) =>
    api<{ machine: Machine }>('/v1/machines', { method: 'POST', body: m }),
  update: (id: string, m: Pick<Machine, 'name' | 'location' | 'notes'>) =>
    api<{ machine: Machine }>(`/v1/machines/${id}`, { method: 'PUT', body: { id, ...m } }),
  delete: (id: string) => api<{}>(`/v1/machines/${id}`, { method: 'DELETE' })
};

// --- Exercises ---

export interface ExerciseInput {
  name: string;
  kind: ExerciseKind;
  machineId?: string;
  goalCount?: number;
  goalDurationSeconds?: number;
  goalSets?: number;
  goalWeightLb?: number;
  goalDistanceMeters?: number;
  instructions?: string;
}

export const exercises = {
  list: (includeArchived = false) =>
    api<{ exercises?: Exercise[] }>(`/v1/exercises${includeArchived ? '?includeArchived=true' : ''}`),
  get: (id: string) => api<{ exercise: Exercise }>(`/v1/exercises/${id}`),
  create: (e: ExerciseInput) =>
    api<{ exercise: Exercise }>('/v1/exercises', {
      method: 'POST',
      body: { ...e, instructions: e.instructions ?? '' }
    }),
  update: (id: string, e: ExerciseInput) =>
    api<{ exercise: Exercise }>(`/v1/exercises/${id}`, {
      method: 'PUT',
      body: { id, ...e, instructions: e.instructions ?? '' }
    }),
  archive: (id: string) => api<{}>(`/v1/exercises/${id}`, { method: 'DELETE' })
};

// --- Routines ---

export interface RoutineInput {
  name: string;
  // Ordered steps: exercises and/or supplements.
  items: RoutineItemInput[];
  alternateSets: boolean;
  days?: DayOfWeek[];
}

export const routines = {
  list: (includeArchived = false) =>
    api<{ routines?: Routine[] }>(`/v1/routines${includeArchived ? '?includeArchived=true' : ''}`),
  get: (id: string) => api<{ routine: Routine }>(`/v1/routines/${id}`),
  create: (r: RoutineInput) => api<{ routine: Routine }>('/v1/routines', { method: 'POST', body: r }),
  update: (id: string, r: RoutineInput) => api<{ routine: Routine }>(`/v1/routines/${id}`, { method: 'PUT', body: { id, ...r } }),
  archive: (id: string) => api<{}>(`/v1/routines/${id}`, { method: 'DELETE' }),
  start: (routineId: string) =>
    api<{ run: RoutineRun }>(`/v1/routines/${routineId}:start`, { method: 'POST', body: { routineId } }),
  getRun: (runId: string) => api<{ run: RoutineRun }>(`/v1/routine-runs/${runId}`),
  checkpointRun: (runId: string, checkpoint: RoutineRunCheckpoint) =>
    api<{ run: RoutineRun }>(`/v1/routine-runs/${runId}:checkpoint`, {
      method: 'POST',
      body: { runId, checkpoint }
    }),
  endRun: (runId: string, overallRpe?: number) =>
    api<{ run: RoutineRun }>(`/v1/routine-runs/${runId}:end`, { method: 'POST', body: { runId, overallRpe } }),
  activeRuns: () => api<{ runs?: ActiveRoutineRun[] }>('/v1/routine-runs/active')
};

// --- Supplements ---

export interface SupplementInput {
  name: string;
  dosage: number;
  unit: string;
  instructions?: string;
  days?: DayOfWeek[];
  timing?: SupplementTiming;
  customTimingLabel?: string;
  // Replaces the routine links; empty/omitted = independent.
  routineIds?: string[];
}

export const supplements = {
  list: (includeArchived = false) =>
    api<{ supplements?: Supplement[] }>(`/v1/supplements${includeArchived ? '?includeArchived=true' : ''}`),
  get: (id: string) => api<{ supplement: Supplement }>(`/v1/supplements/${id}`),
  create: (s: SupplementInput) =>
    api<{ supplement: Supplement }>('/v1/supplements', { method: 'POST', body: s }),
  update: (id: string, s: SupplementInput) =>
    api<{ supplement: Supplement }>(`/v1/supplements/${id}`, { method: 'PUT', body: { id, ...s } }),
  archive: (id: string) => api<{}>(`/v1/supplements/${id}`, { method: 'DELETE' }),
  logIntake: (supplementId: string, status: IntakeStatus, dosage?: number) =>
    api<{ intake: SupplementIntake }>('/v1/supplements/' + supplementId + ':intake', {
      method: 'POST',
      body: { supplementId, status, dosage, clientId: uuid() }
    }),
  listIntakes: (params: { supplementId?: string; from?: string; to?: string; limit?: number } = {}) => {
    const q = new URLSearchParams();
    if (params.supplementId) q.set('supplementId', params.supplementId);
    if (params.from) q.set('from', params.from);
    if (params.to) q.set('to', params.to);
    if (params.limit !== undefined) q.set('limit', String(params.limit));
    const qs = q.toString();
    return api<{ intakes?: SupplementIntake[] }>(`/v1/supplement-intakes${qs ? `?${qs}` : ''}`);
  }
};

// --- Sessions ---

export interface SessionInput {
  clientId: string;
  exerciseId: string;
  routineRunId?: string;
  startedAt: string; // ISO
  endedAt?: string; // ISO
  status: SessionStatus;
  countCompleted?: number;
  countGoal?: number;
  durationSeconds?: number;
  difficulty?: Difficulty;
  notes?: string;
  setIndex?: number;
  setTotal?: number;
  weightLb?: number;
  // Perceived effort: 1-10; reps in reserve.
  rpe?: number;
  rir?: number;
  // Run/walk data (meters / seconds).
  distanceMeters?: number;
  runDistanceMeters?: number;
  runDurationSeconds?: number;
  longestRunSeconds?: number;
  avgHeartRate?: number;
  maxHeartRate?: number;
}

export interface SessionPatch {
  status?: SessionStatus;
  countCompleted?: number;
  durationSeconds?: number;
  difficulty?: Difficulty;
  notes?: string;
  weightLb?: number;
  rpe?: number;
  rir?: number;
  distanceMeters?: number;
  runDistanceMeters?: number;
  runDurationSeconds?: number;
  longestRunSeconds?: number;
  avgHeartRate?: number;
  maxHeartRate?: number;
}

export const sessions = {
  log: (s: SessionInput) =>
    api<{ session: Session }>('/v1/sessions', {
      method: 'POST',
      body: { ...s, notes: s.notes ?? '' }
    }),
  list: (params: { from?: string; to?: string; exerciseId?: string; routineRunId?: string; limit?: number } = {}) => {
    const q = new URLSearchParams();
    if (params.from) q.set('from', params.from);
    if (params.to) q.set('to', params.to);
    if (params.exerciseId) q.set('exerciseId', params.exerciseId);
    if (params.routineRunId) q.set('routineRunId', params.routineRunId);
    if (params.limit !== undefined) q.set('limit', String(params.limit));
    const qs = q.toString();
    return api<{ sessions?: Session[] }>(`/v1/sessions${qs ? `?${qs}` : ''}`);
  },
  update: (id: string, patch: SessionPatch) =>
    api<{ session: Session }>(`/v1/sessions/${id}`, {
      method: 'PUT',
      body: { id, ...patch }
    }),
  remove: (id: string) => api<{}>(`/v1/sessions/${id}`, { method: 'DELETE' })
};

// --- Reports ---

export const reports = {
  weekly: (week?: string) =>
    api<{ report: PeriodReport }>(`/v1/reports/weekly${week ? `?week=${encodeURIComponent(week)}` : ''}`),
  monthly: (month?: string) =>
    api<{ report: PeriodReport }>(`/v1/reports/monthly${month ? `?month=${encodeURIComponent(month)}` : ''}`)
};