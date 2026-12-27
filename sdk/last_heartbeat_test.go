package sutra

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/debrajrout/sutra/sdk/api"
)

// attemptServer is a fake server that records the requests of one activity attempt.
type attemptServer struct {
	mu       sync.Mutex
	requests []string // the last path element, plus the details of a heartbeat
	// heartbeat answers the n-th heartbeat request (from 1); nil accepts them all.
	heartbeat func(n int, w http.ResponseWriter, r *http.Request)
	beats     int
}

func (s *attemptServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req api.HeartbeatRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	name := path.Base(r.URL.Path)
	s.mu.Lock()
	if name == "heartbeat" {
		s.beats++
		name += " " + string(req.Details)
	}
	s.requests = append(s.requests, name)
	n := s.beats
	s.mu.Unlock()
	if err == nil && path.Base(r.URL.Path) == "heartbeat" && s.heartbeat != nil {
		s.heartbeat(n, w, r)
		return
	}
	w.Write([]byte("{}"))
}

func (s *attemptServer) start(t *testing.T) *Worker {
	t.Helper()
	server := httptest.NewServer(s)
	t.Cleanup(server.Close)
	client, err := NewClient(ClientOptions{URL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	return NewWorker(client, "q", WorkerOptions{})
}

func (s *attemptServer) check(t *testing.T, want ...string) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !slices.Equal(s.requests, want) {
		t.Fatalf("requests = %q, want %q", s.requests, want)
	}
}

func runAttempt(w *Worker, timeout time.Duration, fn func(context.Context) error) {
	RegisterActivity(w, "import", func(ctx context.Context, _ any) (any, error) { return nil, fn(ctx) })
	w.runActivityTask(&api.ActivityTask{TaskID: 1, Name: "import",
		Options: api.ActivityOptions{HeartbeatTimeout: api.Duration(timeout)}})
}

func recordAndReturn(err error) func(context.Context) error {
	return func(ctx context.Context) error {
		RecordHeartbeat(ctx, 500)
		return err
	}
}

var errRow = errors.New("bad row")

func TestLastHeartbeatByOutcome(t *testing.T) {
	for _, test := range []struct {
		name    string
		timeout time.Duration
		err     error
		want    []string
	}{
		{"failure", 30 * time.Second, errRow, []string{"heartbeat 500", "fail"}},
		{"success", 30 * time.Second, nil, []string{"complete"}},
		{"no heartbeat timeout", 0, errRow, []string{"fail"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			s := &attemptServer{}
			runAttempt(s.start(t), test.timeout, recordAndReturn(test.err))
			s.check(t, test.want...)
		})
	}
}

func TestLastHeartbeatBeforeShutdownRelease(t *testing.T) {
	s := &attemptServer{}
	w := s.start(t)
	runAttempt(w, 30*time.Second, func(ctx context.Context) error {
		RecordHeartbeat(ctx, 500)
		w.stopActs()
		<-ctx.Done()
		return ctx.Err()
	})
	s.check(t, "heartbeat 500", "release")
}

func TestLastHeartbeatLeaseLostReportsNothing(t *testing.T) {
	s := &attemptServer{heartbeat: func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"code":"LEASE_LOST"}`))
	}}
	runAttempt(s.start(t), 30*time.Second, recordAndReturn(errRow))
	s.check(t, "heartbeat 500")
}

func TestLastHeartbeatHangStillReportsFailure(t *testing.T) {
	s := &attemptServer{heartbeat: func(_ int, _ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }}
	start := time.Now()
	runAttempt(s.start(t), 600*time.Millisecond, recordAndReturn(errRow))
	// The limit is a third of this heartbeat timeout: the lease must still be live for the report.
	if took := time.Since(start); took >= 600*time.Millisecond {
		t.Errorf("the failure report waited %v for a hanging heartbeat", took)
	}
	s.check(t, "heartbeat 500", "fail")
}

// Progress that was on its way when the attempt ended is still unsent progress.
func TestLastHeartbeatResendsInterruptedOne(t *testing.T) {
	inFlight := make(chan struct{})
	s := &attemptServer{heartbeat: func(n int, w http.ResponseWriter, r *http.Request) {
		if n == 1 {
			close(inFlight)
			<-r.Context().Done()
			return
		}
		w.Write([]byte("{}"))
	}}
	runAttempt(s.start(t), 3*time.Second, func(ctx context.Context) error {
		RecordHeartbeat(ctx, 500)
		select {
		case <-inFlight:
		case <-time.After(5 * time.Second):
			t.Error("the background heartbeat never started")
		}
		return errRow
	})
	s.check(t, "heartbeat 500", "heartbeat 500", "fail")
}
