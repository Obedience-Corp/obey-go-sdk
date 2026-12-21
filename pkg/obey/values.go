package obey

import (
	"encoding/json"
	"time"
)

type ProtocolVersion struct {
	Name    string
	Version int
}
type SessionRef struct {
	CampID    string `json:"camp_id"`
	SessionID string `json:"session_id"`
}
type TurnRef struct {
	SessionRef
	TurnID         string `json:"turn_id"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
	ClientRef      string `json:"client_ref,omitempty"`
}
type TurnStatus string // canonical TURN_*; unknown strings/numeric enum text retained
const (
	TurnQueued            TurnStatus = "TURN_QUEUED"
	TurnRunning           TurnStatus = "TURN_RUNNING"
	TurnCompleted         TurnStatus = "TURN_COMPLETED"
	TurnFailed            TurnStatus = "TURN_FAILED"
	TurnCanceled          TurnStatus = "TURN_CANCELLED"
	TurnRecoveryRequired  TurnStatus = "TURN_RECOVERY_REQUIRED"
	TurnHistoricalUnknown TurnStatus = "TURN_HISTORICAL_UNKNOWN"
)

type Acceptance struct {
	Raw           json.RawMessage // Original accepted-turn payload, copied on return.
	Ref           TurnRef
	Status        TurnStatus
	QueuePosition *uint32
	Deduplicated  bool
}
type TurnState struct {
	Ref                                              TurnRef
	Status                                           TurnStatus
	Version                                          int64
	QueuePosition                                    *uint32
	RequestedProvider, RequestedModel, RequestedMode string
	LatestAttemptID                                  string
	RecoveryRequired                                 bool
	RecoveryReason                                   string
	Usage                                            Usage
	ErrorCode, ErrorMessage                          string
	Raw                                              json.RawMessage
}
type StreamFidelity string

const (
	FidelityFinalOnly StreamFidelity = "final_only"
	FidelityLive      StreamFidelity = "live"
)

// Limits default to 64 MiB record/result/shutdown, 64 KiB stderr, queue 16 and shutdown 10s.
// Zero selects the default; negative values are invalid.
type Limits struct {
	// MaxShutdownBytes bounds cancellation-only retained records: payload bytes
	// plus 64 bytes per record. Zero defaults to 64 MiB; negative is invalid.
	MaxShutdownBytes int64
	MaxRecordBytes   int64
	MaxResultBytes   int64
	StderrTailBytes  int
	EventQueueSize   int
	ShutdownGrace    time.Duration
}

type SessionOptions struct {
	Provider, Model, Camp, WorkingDirectory, Agent, AgentProfile, Mode, ReasoningEffort, FestivalID, TaskID string
	// TimerOwner shares the timers the session's model sets with every
	// session in the camp created with the same owner, so a client that
	// replaces its session keeps them. Empty: the session owns its own.
	// Needs an Obey that reports the session_timers protocol.
	TimerOwner string
	// TimerPromptsToClient: a due timer with a prompt is not run by the daemon
	// as a turn; it comes as EventTimerFired with TimerFired.Prompt set, for
	// the client to run as its own turn. Needs session_timers version 2.
	TimerPromptsToClient bool
	// MinContext is the smallest context window, in tokens, the session needs.
	// A pool session is placed only on members whose context holds it, and
	// Obey refuses the session when no member can. Zero leaves it unset;
	// negative values are invalid_options. Needs the session_min_context
	// protocol (Obey 0.15.0 or later).
	MinContext int
	Config     json.RawMessage
}
type RunOptions struct {
	SessionOptions
	Files             []string
	Timeout           *time.Duration
	RequireLiveEvents bool
}
type SendOptions struct {
	// Mode persists on the session; Model applies only to this accepted turn.
	Mode, Model, ClientRef, IdempotencyKey string
	Files                                  []string
}
type AttachOptions struct {
	FromSequence  uint64
	BackfillLimit uint32
	NoBackfill    bool
}
type TranscriptOptions struct {
	Cursor   string
	PageSize uint32
}
type ObserveOptions struct {
	Camp       string
	SessionIDs []string
	Follow     bool
	Tail       uint32
	Cursor     string
}
type Usage struct {
	InputTokens, OutputTokens, CachedTokens int64
	Latency                                 time.Duration
	Complete                                *bool
	CostUSDTicks                            *int64
	CostIsPartial                           *bool
}
type CleanupDisposition string

const (
	CleanupNotOwned   CleanupDisposition = "not_owned"
	CleanupStopped    CleanupDisposition = "stopped"
	CleanupStopFailed CleanupDisposition = "stop_failed"
	CleanupUnknown    CleanupDisposition = "unknown"
)

type Result struct {
	OutputSource, OutputFidelity          string
	HighWaterSequence                     *uint64
	RequestedSessionID, ObservedSessionID string
	Text                                  string
	// PoolMember and Node name the pool member and machine that served the
	// turn, as on Completion. Both are empty when Obey does not report them.
	// Turn.Wait reads them from the turn's latest attempt.
	// RunPrompt and StreamPrompt report them only when the run names a camp
	// (SessionOptions.Camp or WithCamp); without one the run uses protocol v1
	// final-only output, which does not carry them.
	PoolMember, Node string
	Session          SessionRef
	TurnID           string
	Usage            Usage
	Protocol         ProtocolVersion
	Cleanup          CleanupDisposition
	Diagnostics      []Diagnostic
}
type Diagnostic struct {
	Code, Message, Severity string
	DaemonCode              *int32
	Details                 json.RawMessage
}
type Error struct {
	validatedCLIRecord bool // Set only from a fully validated failed CLI invocation.
	// RawRecord preserves additional CLI scope/uncertainty fields without parsing
	// diagnostic text. Returned raw values are copies owned by the caller.
	RawRecord                                                   json.RawMessage
	RequestedSessionID, ObservedSessionID, TargetTurnID, CallID string
	DecisionIndeterminate                                       bool
	Code, Operation                                             string
	Protocol                                                    ProtocolVersion
	Session                                                     SessionRef
	TurnID, IdempotencyKey, ClientRef                           string
	DaemonCode                                                  *int32
	GRPCCode                                                    string
	ExitCode                                                    *int
	StderrTail                                                  string
	Details                                                     json.RawMessage
	Diagnostics                                                 []Diagnostic
	AcceptanceIndeterminate                                     bool
	Cause                                                       error
}

// Implement Error() and Unwrap() preserving errors.Is context and errors.As process causes.
type EventKind string

const (
	EventUnknown        EventKind = "unknown"
	EventSessionCreated EventKind = "session_created"
	EventError          EventKind = "error"
	EventTerminal       EventKind = "terminal"
	EventCompletion     EventKind = "completion"
	EventDelta          EventKind = "message_delta"
	EventToolCall       EventKind = "tool_call"
	EventToolResult     EventKind = "tool_result"
	EventApproval       EventKind = "approval"
	EventReceipt        EventKind = "receipt"
	EventMarker         EventKind = "marker"
	EventBackfill       EventKind = "backfill"
	EventActivity       EventKind = "activity"
	EventDrop           EventKind = "drop"
	// EventTimerFired is a reminder the session's model set coming due:
	// Event.TimerFired says which. It belongs to no turn and starts none; a
	// client announces it. A timer with a prompt starts a turn instead.
	EventTimerFired EventKind = "timer_fired"
)

type ActivityHistoryEvent struct {
	ID                                                                     string
	Session                                                                SessionRef
	GroupID                                                                string
	Sequence                                                               uint64
	Kind, Message, ActivityType, OldStatus, NewStatus, Metadata, Timestamp string
	Raw                                                                    json.RawMessage
}
type ActivityHistoryPage struct {
	Entries    []ActivityHistoryEvent
	NextCursor string
	HasMore    bool
	Raw        json.RawMessage
}
type Event struct {
	ObservedSessionID, TargetTurnID, CallID, OutputSource, OutputFidelity string
	DecisionIndeterminate                                                 bool
	HighWaterSequence                                                     *uint64
	History                                                               *ActivityHistoryPage
	Kind                                                                  EventKind
	Protocol                                                              ProtocolVersion
	PayloadType                                                           string
	Session                                                               SessionRef
	RequestedSessionID                                                    string
	TurnID                                                                string
	DurableSequence                                                       *uint64
	RawRecord, RawPayload                                                 json.RawMessage
	Completion                                                            *Completion
	Delta                                                                 *MessageDelta
	ToolCall                                                              *ToolCall
	ToolResult                                                            *ToolResult
	Approval                                                              *Approval
	Receipt                                                               *Acceptance
	Marker                                                                *AttachMarker
	Backfill                                                              *TranscriptEntry
	DroppedCount                                                          *int64
	Diagnostic                                                            *Diagnostic
	Terminal                                                              *Terminal
	TimerFired                                                            *TimerFired
}

// TimerFired is a reminder that came due (EventTimerFired).
type TimerFired struct {
	TimerID, Label string
	DueAt          time.Time
	// Late is how long after DueAt it fired, for example after the machine
	// slept or while no session of its owner ran.
	Late time.Duration
	// RepeatsLeft is how many more times a repeating timer goes off.
	RepeatsLeft int
	// Prompt is the timer's request, set only for a session created with
	// SessionOptions.TimerPromptsToClient; the client runs it.
	Prompt string
}

// Timer is a pending timer a session's model set (Session.Timers).
type Timer struct {
	TimerID, Label string
	DueAt          time.Time
	// Length is the countdown it was set with; zero for a clock time.
	Length time.Duration
	// HasPrompt is true when it starts a turn instead of reminding.
	HasPrompt bool
	// Every is the repeat interval; zero when it does not repeat.
	Every time.Duration
	// RepeatsLeft counts the next firing too; zero when it does not repeat.
	RepeatsLeft int
	Raw         json.RawMessage
}
type Completion struct {
	Text, Model, StopReason string
	// PoolMember names the pool member that served the turn; empty when the
	// session's provider is not a pool.
	PoolMember string
	// Node is the machine that served the turn: "local" for the machine
	// running Obey, otherwise a paired machine ID. Empty when unknown,
	// including output from Obey releases before 0.15.0.
	Node  string
	Usage Usage
}
type MessageDelta struct {
	Text        string
	ContentKind string
}
type ToolCall struct{ CallID, Name, Arguments string }
type ToolResult struct {
	CallID, Content, Error string
	Success                *bool
}
type Terminal struct {
	Status, Outcome string
	Cleanup         CleanupDisposition
}
type Approval struct {
	Session                     SessionRef
	CallID, ToolName, Arguments string
	RequestedAt, ExpiresAt      *time.Time
	Raw                         json.RawMessage
}
type ApprovalDecision struct {
	CallID  string
	Approve bool
	Reason  string
}
type AttachMarker struct {
	Type              string
	HighWaterSequence uint64
	CurrentTurnID     string
	CurrentTurnStatus TurnStatus
	CurrentAttemptID  string
	Queue             []QueuedTurn
	RecoveryRequired  bool
	RecoveryReason    string
	SnapshotVersion   int64
	PendingApprovals  []Approval
}
type QueuedTurn struct {
	TurnID             string
	Position           uint32
	Status             TurnStatus
	Version            int64
	ClientRef, Preview string
}
type TranscriptEntry struct {
	ActivityType                                                         string
	ID                                                                   string
	Session                                                              SessionRef
	Sequence                                                             uint64
	Timestamp                                                            *time.Time
	Actor, Kind, Content, ToolName, ToolCallID, Error, TurnID, AttemptID string
	Success                                                              *bool
	Metadata                                                             json.RawMessage
	Raw                                                                  json.RawMessage
}
type TranscriptPage struct {
	Raw        json.RawMessage
	Entries    []TranscriptEntry
	NextCursor string
	HasMore    bool
}
type CancelResult struct {
	Status TurnStatus // Acknowledged disposition; physical exit may follow.
	State  *TurnState // Optional scope-checked protojson snapshot, if supplied.
}
type Capabilities struct {
	Schema        string
	ReportVersion int
	Protocols     map[string]ProtocolSupport
	HealthStatus  string
	Diagnostics   []Diagnostic
	Raw           json.RawMessage
}
type ProtocolSupport struct {
	Protocol string
	Versions []int
}
type DaemonStatus struct {
	Version, Hostname   string
	CapabilitiesPresent bool
	Features            map[string]bool
	Raw                 json.RawMessage
}
