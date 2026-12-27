package sutra

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// ActivityInfo describes the running activity attempt.
type ActivityInfo struct {
	WorkflowID   string
	RunID        string
	WorkflowType string
	Name         string
	Attempt      int // 1 for the first attempt
	// IdempotencyKey is the same for every attempt of this activity (run_id/seq).
	// Pass it to outside systems so a retried attempt does not do the work twice.
	IdempotencyKey string
	// Deadline is when this attempt's start-to-close timeout ends (zero if none).
	Deadline time.Time
}

type activityState struct {
	info ActivityInfo
	prev json.RawMessage // heartbeat details from the last attempt

	log                                *slog.Logger
	noHeartbeatTimeout                 bool // nothing sends this attempt's heartbeats
	warnedNoTimeout, warnedUnencodable atomic.Bool

	mu         sync.Mutex
	details    json.RawMessage
	dirty      bool
	recordedAt time.Time
}

type activityKey struct{}

func activityFrom(ctx context.Context) *activityState {
	s, _ := ctx.Value(activityKey{}).(*activityState)
	return s
}

// GetActivityInfo returns information about the current activity attempt.
func GetActivityInfo(ctx context.Context) ActivityInfo {
	if s := activityFrom(ctx); s != nil {
		return s.info
	}
	return ActivityInfo{}
}

// RecordHeartbeat tells Sutra this activity is alive, with optional progress details
// (e.g. rows done). It never blocks: the SDK sends the latest details in the background.
// Activities with a HeartbeatTimeout must call it more often than that timeout.
//
// Heartbeats are sent only for activities with a HeartbeatTimeout. Details that
// cannot be encoded as JSON are dropped and the last good ones are kept. The worker
// logs a warning for either mistake, once per attempt.
//
// If Sutra says this worker no longer owns the activity (it timed out and was
// retried elsewhere, or the workflow was terminated), ctx is canceled — stop work.
func RecordHeartbeat(ctx context.Context, details any) {
	s := activityFrom(ctx)
	if s == nil {
		return
	}
	if s.noHeartbeatTimeout {
		s.warnOnce(&s.warnedNoTimeout, "activity heartbeat is not sent: set HeartbeatTimeout in the ActivityOptions to save progress")
	}
	var b json.RawMessage
	var err error
	if details != nil {
		b, err = json.Marshal(details)
	}
	if err != nil {
		s.warnOnce(&s.warnedUnencodable, "activity heartbeat details cannot be encoded as JSON, keeping the last good ones: pass a JSON-encodable value to RecordHeartbeat", "error", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err == nil {
		s.details = b
	}
	s.dirty, s.recordedAt = true, time.Now()
}

func (s *activityState) warnOnce(warned *atomic.Bool, msg string, args ...any) {
	if warned.CompareAndSwap(false, true) {
		s.log.Warn(msg, append(args, "activity", s.info.Name, "workflow_id", s.info.WorkflowID)...)
	}
}

// HeartbeatDetails decodes the details saved by the last heartbeat of an earlier
// attempt into out. Returns false if there are none. Use it to resume where the
// previous attempt stopped.
func HeartbeatDetails(ctx context.Context, out any) bool {
	s := activityFrom(ctx)
	if s == nil || len(s.prev) == 0 || string(s.prev) == "null" {
		return false
	}
	return json.Unmarshal(s.prev, out) == nil
}

func (s *activityState) takeHeartbeat() (json.RawMessage, time.Time, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dirty {
		return nil, time.Time{}, false
	}
	s.dirty = false
	return s.details, s.recordedAt, true
}

// Retry a failed checkpoint only while the original progress report is fresh.
// A concurrent RecordHeartbeat supersedes it, including a heartbeat with no details.
func (s *activityState) retryHeartbeat(details json.RawMessage, recordedAt time.Time, timeout time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dirty && time.Since(recordedAt) < timeout {
		s.details, s.recordedAt, s.dirty = details, recordedAt, true
	}
}
