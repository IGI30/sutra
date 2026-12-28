package sutra

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/debrajrout/sutra/sdk/api"
)

func TestWorkerRecoversHandlerPanics(t *testing.T) {
	t.Run("activity", func(t *testing.T) {
		def := activityDef{run: func(context.Context, json.RawMessage) (json.RawMessage, error) {
			panic("activity broke")
		}}
		out, err := safeRun(context.Background(), def, nil, nil)
		var failure *api.Error
		if out != nil || !errors.As(err, &failure) || failure.Type != "Panic" || failure.Message != "activity broke" || failure.NonRetryable {
			t.Fatalf("unexpected activity panic result: %s, %v", out, err)
		}
	})

	for _, name := range []string{"workflow", "sutra.Go"} {
		t.Run(name, func(t *testing.T) {
			def := workflowDef{run: func(ctx Context, _ json.RawMessage) (json.RawMessage, error) {
				if name == "sutra.Go" {
					Go(ctx, func(Context) { panic("branch broke") })
					Await(ctx, func() bool { return false })
				}
				panic("workflow broke")
			}}
			req, failure := replay(def, &api.WorkflowTask{TaskNumber: 1})
			want := "workflow broke"
			if name == "sutra.Go" {
				want = "branch broke"
			}
			if req != nil || failure == nil || failure.Type != "Panic" || !strings.Contains(failure.Message, want) {
				t.Fatalf("unexpected replay result: %+v, %+v", req, failure)
			}
		})
	}
}

// explodingActivity is named so that the test can look for it in the logged stack.
func explodingActivity(context.Context, any) (any, error) {
	var m map[string]int
	m["x"] = 1
	return nil, nil
}

func TestActivityPanicIsLoggedWithItsStack(t *testing.T) {
	run := func(t *testing.T, fn func(context.Context, any) (any, error)) (log string, failure api.Error) {
		t.Helper()
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/fail") {
				var req api.FailActivityRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
				}
				failure = req.Error
			}
			w.Write([]byte("{}"))
		}))
		defer s.Close()
		client, err := NewClient(ClientOptions{URL: s.URL})
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		w := NewWorker(client, "q", WorkerOptions{Logger: slog.New(slog.NewTextHandler(&buf, nil))})
		RegisterActivity(w, "import-rows", fn)
		w.runActivityTask(&api.ActivityTask{TaskID: 1, Name: "import-rows", WorkflowID: "wf-1", RunID: "run-1", Attempt: 3})
		return buf.String(), failure
	}

	t.Run("a panic", func(t *testing.T) {
		log, failure := run(t, explodingActivity)
		for _, want := range []string{"level=ERROR", "activity=import-rows", "workflow_id=wf-1", "run_id=run-1", "attempt=3", "explodingActivity"} {
			if !strings.Contains(log, want) {
				t.Errorf("log lacks %q:\n%s", want, log)
			}
		}
		if failure.Type != "Panic" || !strings.Contains(failure.Message, "assignment to entry in nil map") || strings.Contains(failure.Message, "explodingActivity") {
			t.Errorf("the failure must stay short and without the stack: %+v", failure)
		}
	})

	t.Run("an error", func(t *testing.T) {
		log, failure := run(t, func(context.Context, any) (any, error) { return nil, errors.New("plain failure") })
		if strings.Contains(log, "stack") || strings.Contains(log, "panicked") {
			t.Errorf("an ordinary error must not log a stack:\n%s", log)
		}
		if failure.Message != "plain failure" {
			t.Errorf("failure = %+v", failure)
		}
	})
}
