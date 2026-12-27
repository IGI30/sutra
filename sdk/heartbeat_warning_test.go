package sutra

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/debrajrout/sutra/sdk/api"
)

// runHeartbeatActivity runs one attempt of fn against server and returns the worker's log.
func runHeartbeatActivity(t *testing.T, server http.HandlerFunc, timeout time.Duration, fn func(context.Context)) string {
	t.Helper()
	s := httptest.NewServer(server)
	defer s.Close()
	client, err := NewClient(ClientOptions{URL: s.URL})
	if err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	w := NewWorker(client, "q", WorkerOptions{Logger: slog.New(slog.NewTextHandler(&log, nil))})
	RegisterActivity(w, "import-rows", func(ctx context.Context, _ any) (any, error) {
		fn(ctx)
		return nil, nil
	})
	w.runActivityTask(&api.ActivityTask{TaskID: 1, Name: "import-rows",
		Options: api.ActivityOptions{HeartbeatTimeout: api.Duration(timeout)}})
	return log.String()
}

func TestHeartbeatUnencodableDetailsKeepLastProgress(t *testing.T) {
	beats := make(chan string, 10)
	next := func() string {
		select {
		case details := <-beats:
			return details
		case <-time.After(2 * time.Second):
			t.Error("no heartbeat arrived")
			return ""
		}
	}
	log := runHeartbeatActivity(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/heartbeat") {
			var req api.HeartbeatRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error(err)
			}
			beats <- string(req.Details)
		}
		w.Write([]byte("{}"))
	}, 300*time.Millisecond, func(ctx context.Context) {
		RecordHeartbeat(ctx, 42)
		RecordHeartbeat(ctx, func() {})
		if got := next(); got != "42" {
			t.Errorf("unencodable details replaced unsent progress: %q", got)
		}
		RecordHeartbeat(ctx, func() {})
		if got := next(); got != "42" {
			t.Errorf("unencodable details were not sent as a sign of life with the last progress: %q", got)
		}
	})
	if n := strings.Count(log, "cannot be encoded"); n != 1 {
		t.Fatalf("want one encoding warning, got %d:\n%s", n, log)
	}
	for _, want := range []string{"level=WARN", "activity=import-rows", "unsupported type: func()"} {
		if !strings.Contains(log, want) {
			t.Errorf("warning lacks %q:\n%s", want, log)
		}
	}
}

func TestHeartbeatWithoutTimeoutWarnsOnce(t *testing.T) {
	done := func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("{}")) }
	log := runHeartbeatActivity(t, done, 0, func(ctx context.Context) {
		var calls sync.WaitGroup
		for i := range 100 {
			calls.Go(func() { RecordHeartbeat(ctx, i) })
		}
		calls.Wait()
	})
	if n := strings.Count(log, "level=WARN"); n != 1 {
		t.Fatalf("want one warning, got %d:\n%s", n, log)
	}
	for _, want := range []string{"activity=import-rows", "HeartbeatTimeout"} {
		if !strings.Contains(log, want) {
			t.Errorf("warning lacks %q:\n%s", want, log)
		}
	}
}

func TestHeartbeatOutsideWorkerDoesNothing(t *testing.T) {
	RecordHeartbeat(context.Background(), func() {})
}
