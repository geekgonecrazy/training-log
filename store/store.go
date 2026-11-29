// Package store defines the storage interface used by controllers.
//
// The shape is store.Users().Get(ctx, id), one sub-store per domain. The
// concrete SQLite implementation lives in store/sqlite. All methods take
// context and explicit user_id where ownership matters; the controllers
// pull user_id from the request context (set by auth middleware).
package store

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("conflict")
	ErrForbidden = errors.New("forbidden")
)

// Store is the top-level handle. Sub-stores share the same DB connection.
type Store interface {
	Users() UserStore
	RefreshTokens() RefreshTokenStore
	OAuthClients() OAuthClientStore
	OAuthCodes() OAuthCodeStore
	Machines() MachineStore
	Exercises() ExerciseStore
	Routines() RoutineStore
	Sessions() SessionStore
	Supplements() SupplementStore
	Reports() ReportStore
	Close() error
}

// --- Users ---

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Name         string
	CreatedAt    time.Time
}

type UserStore interface {
	Create(ctx context.Context, email, passwordHash, name string) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	// Update changes profile fields. Email uniqueness is enforced
	// (case-insensitive); ErrConflict when taken.
	Update(ctx context.Context, id int64, email, name string) (*User, error)
	// UpdatePassword replaces the password hash (auth flow verifies the
	// current password first).
	UpdatePassword(ctx context.Context, id int64, passwordHash string) error
}

// --- Refresh tokens ---

type RefreshToken struct {
	ID        int64
	UserID    int64
	TokenHash string
	FamilyID  string
	ExpiresAt time.Time
	CreatedAt time.Time
	RevokedAt *time.Time
	UserAgent string
	// OAuth-issued tokens carry the DCR client_id ("" = browser session),
	// the granted scope, and the last rotation time (for "last active" UI).
	ClientID   string
	Scope      string
	LastUsedAt *time.Time
}

type RefreshTokenStore interface {
	Create(ctx context.Context, t *RefreshToken) (int64, error)
	GetByHash(ctx context.Context, tokenHash string) (*RefreshToken, error)
	Revoke(ctx context.Context, id int64, at time.Time) error
	RevokeFamily(ctx context.Context, familyID string, at time.Time) error
	// RevokeByClient revokes every token family granted to an OAuth client.
	RevokeByClient(ctx context.Context, clientID string, at time.Time) error
	// RevokeAllForUser revokes every refresh token (browser sessions and
	// OAuth clients alike) — "sign out everywhere".
	RevokeAllForUser(ctx context.Context, userID int64, at time.Time) error
	// TouchLastUsed updates the rotation timestamp shown in the UI.
	TouchLastUsed(ctx context.Context, id int64, at time.Time) error
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
	// ClientSummaries aggregates a user's OAuth clients (connected apps) with
	// their activity state, for the management UI.
	ClientSummaries(ctx context.Context, userID int64) ([]*ConnectedAppSummary, error)
	// HasClient reports whether the user holds any token issued to clientID —
	// the ownership check for revocation calls.
	HasClient(ctx context.Context, userID int64, clientID string) (bool, error)
}

// ConnectedAppSummary is one OAuth client's aggregated token state.
type ConnectedAppSummary struct {
	ClientID     string
	Name         string
	ConnectedAt  time.Time
	LastActiveAt time.Time
	Active       bool
}

// --- OAuth ---

type OAuthClient struct {
	ClientID     string
	Name         string
	RedirectURIs []string // exact-match list
	CreatedAt    time.Time
}

type OAuthClientStore interface {
	Create(ctx context.Context, c *OAuthClient) error
	Get(ctx context.Context, clientID string) (*OAuthClient, error)
	List(ctx context.Context) ([]*OAuthClient, error)
	Delete(ctx context.Context, clientID string) error
}

type OAuthCode struct {
	CodeHash        string
	UserID          int64
	ClientID        string
	RedirectURI     string
	Scope           string
	CodeChallenge   string
	ChallengeMethod string
	ExpiresAt       time.Time
	ConsumedAt      *time.Time
	CreatedAt       time.Time
}

type OAuthCodeStore interface {
	Create(ctx context.Context, c *OAuthCode) error
	// Consume atomically fetches and marks the code used; returns
	// ErrNotFound if unknown, already consumed, or expired.
	Consume(ctx context.Context, codeHash string, at time.Time) (*OAuthCode, error)
}

// --- Machines ---

type Machine struct {
	ID        int64
	UserID    int64
	Name      string
	Location  string
	Notes     string
	CreatedAt time.Time
}

type MachineStore interface {
	List(ctx context.Context, userID int64) ([]*Machine, error)
	Get(ctx context.Context, userID, id int64) (*Machine, error)
	Create(ctx context.Context, m *Machine) (int64, error)
	Update(ctx context.Context, m *Machine) error
	Delete(ctx context.Context, userID, id int64) error
}

// --- Exercises ---

type Exercise struct {
	ID                  int64
	UserID              int64
	Name                string
	Kind                int32 // mirrors traininglogv1.ExerciseKind
	MachineID           *int64
	GoalCount           *int32
	GoalDurationSeconds *int32
	Instructions        string
	CreatedAt           time.Time
	ArchivedAt          *time.Time
	GoalSets            *int32
	GoalWeightLb        *float64
	GoalDistanceMeters  *int32
}

type ExerciseStore interface {
	List(ctx context.Context, userID int64, includeArchived bool) ([]*Exercise, error)
	Get(ctx context.Context, userID, id int64) (*Exercise, error)
	Create(ctx context.Context, e *Exercise) (int64, error)
	Update(ctx context.Context, e *Exercise) error
	Archive(ctx context.Context, userID, id int64, at time.Time) error
}

// --- Routines ---

type Routine struct {
	ID            int64
	UserID        int64
	Name          string
	CreatedAt     time.Time
	ArchivedAt    *time.Time
	Items         []*RoutineItem
	AlternateSets bool
	// DaysOfWeek is the weekly schedule (nil/empty = unscheduled).
	DaysOfWeek []time.Weekday
}

type RoutineItem struct {
	ID           int64
	RoutineID    int64
	ExerciseID   int64 // 0 = supplement item
	SupplementID int64 // 0 = exercise item; exactly one of the two is set
	Position     int32
}

// RoutineItemInput is one ordered step when creating/updating a routine:
// exactly one of ExerciseID / SupplementID is non-zero.
type RoutineItemInput struct {
	ExerciseID   int64
	SupplementID int64
}

type RoutineRun struct {
	ID        int64
	UserID    int64
	RoutineID int64
	StartedAt time.Time
	EndedAt   *time.Time
	// Checkpoint is the client's last-reported runner state, used to resume a
	// run that was interrupted (e.g. the OS killed the PWA mid-set). Nil when
	// the run has no checkpoint — and always nil once the run has ended.
	Checkpoint     *RunCheckpoint
	CheckpointedAt *time.Time
	// Overall perceived effort for the whole routine (1-10), rated at the end.
	OverallRPE *int32
}

// RunCheckpoint mirrors the client's runner snapshot (see
// RoutineRunCheckpoint in routine.proto). The server treats it as opaque
// state — it persists and returns it, but doesn't interpret the state
// machine. Stored as JSON in routine_runs.checkpoint_json.
type RunCheckpoint struct {
	Cursor         int32           `json:"cursor"`
	Items          []*RunItemState `json:"items,omitempty"`
	Phase          string          `json:"phase"` // ready | running | awaiting_difficulty
	SetStartedAt   *time.Time      `json:"set_started_at,omitempty"`
	ElapsedSeconds int32           `json:"elapsed_seconds,omitempty"`
	ActualCount    int32           `json:"actual_count,omitempty"`
	ActualWeightLb *float64        `json:"actual_weight_lb,omitempty"`
	Note           string          `json:"note,omitempty"`
}

type RunItemState struct {
	SetsDone  int32 `json:"sets_done"`
	TotalSets int32 `json:"total_sets"`
	Skipped   bool  `json:"skipped"`
}

type RoutineStore interface {
	List(ctx context.Context, userID int64, includeArchived bool) ([]*Routine, error)
	Get(ctx context.Context, userID, id int64) (*Routine, error)
	// Create inserts a routine and replaces its items with exerciseIDs in order.
	// Create inserts a routine and replaces its items with the given ordered
	// steps (exercises and/or supplements).
	Create(ctx context.Context, userID int64, name string, items []RoutineItemInput, alternateSets bool, days []time.Weekday) (*Routine, error)
	// Update changes name + alternateSets + the day schedule, and (if items
	// non-nil) replaces the item set.
	Update(ctx context.Context, userID, id int64, name string, items []RoutineItemInput, alternateSets bool, days []time.Weekday) (*Routine, error)
	Archive(ctx context.Context, userID, id int64, at time.Time) error

	StartRun(ctx context.Context, userID, routineID int64, startedAt time.Time) (*RoutineRun, error)
	// EndRun marks the run ended and (optionally) records the user's overall
	// effort rating (1-10, nil = unrated). Fails with ErrNotFound if the run
	// is missing or already ended.
	EndRun(ctx context.Context, userID, runID int64, endedAt time.Time, overallRPE *int32) (*RoutineRun, error)
	GetRun(ctx context.Context, userID, runID int64) (*RoutineRun, error)
	// CheckpointRun stores the client's runner state on an in-progress run.
	// Fails with ErrNotFound if the run is missing or already ended.
	CheckpointRun(ctx context.Context, userID, runID int64, cp *RunCheckpoint, at time.Time) (*RoutineRun, error)
	// ListActiveRuns returns in-progress runs (ended_at IS NULL), newest
	// first, joined with the routine name.
	ListActiveRuns(ctx context.Context, userID int64) ([]*ActiveRun, error)
}

// ActiveRun is an in-progress routine run with its routine's name.
type ActiveRun struct {
	Run         *RoutineRun
	RoutineName string
}

// --- Sessions ---

type Session struct {
	ID              int64
	UserID          int64
	ExerciseID      int64
	RoutineRunID    *int64
	StartedAt       time.Time
	EndedAt         *time.Time
	Status          int32 // mirrors traininglogv1.SessionStatus
	CountCompleted  *int32
	CountGoal       *int32
	DurationSeconds *int32
	Difficulty      *int32 // mirrors traininglogv1.Difficulty
	Notes           string
	ClientID        string
	SetIndex        *int32
	SetTotal        *int32
	WeightLb        *float64
	// Perceived effort: 1-10; reps in reserve for counted/weighted.
	RPE *int32
	RIR *int32
	// Run/walk data (meters internally). Walking = total − running.
	DistanceMeters     *int32
	RunDistanceMeters  *int32
	RunDurationSeconds *int32
	LongestRunSeconds  *int32
	AvgHeartRate       *int32
	MaxHeartRate       *int32
}

type SessionFilter struct {
	From         *time.Time
	To           *time.Time
	ExerciseID   *int64
	RoutineRunID *int64
	Limit        int32
}

// SessionPatch captures the fields editable on a logged session. A nil pointer
// means "leave unchanged"; the zero value of the inner type means "set to that
// value" (so e.g. *0 reps clears completed count back to zero, while nil keeps
// the existing value).
type SessionPatch struct {
	Status          *int32
	CountCompleted  *int32
	DurationSeconds *int32
	Difficulty      *int32
	Notes           *string
	WeightLb        *float64
	EndedAt         *time.Time
	// Perceived effort: 1-10; reps in reserve for counted/weighted.
	RPE *int32
	RIR *int32
	// Run/walk data.
	DistanceMeters     *int32
	RunDistanceMeters  *int32
	RunDurationSeconds *int32
	LongestRunSeconds  *int32
	AvgHeartRate       *int32
	MaxHeartRate       *int32
}

type SessionStore interface {
	// Log writes a session, idempotent on (user_id, client_id). If a session
	// with the same client_id already exists for the user, returns the existing row.
	Log(ctx context.Context, s *Session) (*Session, error)
	List(ctx context.Context, userID int64, f SessionFilter) ([]*Session, error)
	Get(ctx context.Context, userID, id int64) (*Session, error)
	Update(ctx context.Context, userID, id int64, patch SessionPatch) (*Session, error)
	Delete(ctx context.Context, userID, id int64) error
	// RecentForExercise returns the most recent N sessions for an exercise,
	// newest-first, filtered to completed status. Used by progression.
	RecentCompletedForExercise(ctx context.Context, userID, exerciseID int64, limit int) ([]*Session, error)
}

// --- Supplements ---

type Supplement struct {
	ID                int64
	UserID            int64
	Name              string
	Dosage            float64
	Unit              string
	Instructions      string
	DaysOfWeek        []time.Weekday
	Timing            int32 // mirrors traininglogv1.SupplementTiming
	CustomTimingLabel string
	// Routines this supplement is scheduled with (many-to-many); empty =
	// independent — the supplement rides its own DaysOfWeek.
	RoutineIDs []int64
	CreatedAt  time.Time
	ArchivedAt *time.Time
}

type SupplementIntake struct {
	ID           int64
	UserID       int64
	SupplementID int64
	Status       int32 // mirrors traininglogv1.IntakeStatus
	Dosage       float64
	TakenAt      time.Time
	ClientID     string
}

type SupplementStore interface {
	List(ctx context.Context, userID int64, includeArchived bool) ([]*Supplement, error)
	Get(ctx context.Context, userID, id int64) (*Supplement, error)
	Create(ctx context.Context, s *Supplement) (int64, error)
	Update(ctx context.Context, s *Supplement) error
	Archive(ctx context.Context, userID, id int64, at time.Time) error
	// LogIntake writes an intake, idempotent on (user_id, client_id). If an
	// intake with the same client_id exists, returns the existing row.
	LogIntake(ctx context.Context, i *SupplementIntake) (*SupplementIntake, error)
	ListIntakes(ctx context.Context, userID int64, supplementID *int64, from, to *time.Time, limit int32) ([]*SupplementIntake, error)
}

// --- Reports ---

type ExerciseRollup struct {
	ExerciseID           int64
	ExerciseName         string
	Kind                 int32
	SessionsTotal        int32
	SessionsCompleted    int32
	SessionsSkipped      int32
	SessionsFailed       int32
	TotalCount           int32
	TotalDurationSeconds int32
	AvgDifficulty        float64
	TotalDistanceMeters  int32
	AvgRPE               float64
}

type ReportStore interface {
	Rollup(ctx context.Context, userID int64, from, to time.Time) ([]*ExerciseRollup, error)
	// SupplementRollup returns per-supplement adherence for intakes in
	// [from, to). Scheduled counts days in the range matching each
	// supplement's weekday schedule (or its routine's when linked).
	SupplementRollup(ctx context.Context, userID int64, from, to time.Time) ([]*SupplementRollup, error)
}

type SupplementRollup struct {
	SupplementID   int64
	SupplementName string
	Dosage         float64
	Unit           string
	Scheduled      int32
	Taken          int32
	Skipped        int32
	AdherencePct   float64
}
