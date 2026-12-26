package sutra

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/debrajrout/sutra/sdk/api"
)

// replayWithin replays one task and fails the test if the replay hangs.
func replayWithin(t *testing.T, def workflowDef, task *api.WorkflowTask) (*api.CompleteWorkflowTaskRequest, *api.Error) {
	t.Helper()
	type outcome struct {
		req     *api.CompleteWorkflowTaskRequest
		failure *api.Error
	}
	done := make(chan outcome, 1)
	go func() {
		req, failure := replay(def, task)
		done <- outcome{req, failure}
	}()
	select {
	case o := <-done:
		return o.req, o.failure
	case <-time.After(5 * time.Second):
		t.Fatal("the replay hangs")
		return nil, nil
	}
}

func waitForGoroutines(t *testing.T, before int) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); runtime.NumGoroutine() > before; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("%d goroutines, %d before the replay", runtime.NumGoroutine(), before)
		}
	}
}

func TestWaitWithContextOfAnotherCoroutine(t *testing.T) {
	never := func() bool { return false }
	inGo := func(wait func(outer Context)) func(Context) {
		return func(ctx Context) {
			Go(ctx, func(Context) { wait(ctx) })
			Await(ctx, never)
		}
	}
	for _, tc := range []struct {
		name string
		run  func(Context)
	}{
		{"Sleep", inGo(func(outer Context) { _ = Sleep(outer, time.Hour) })},
		{"Await", inGo(func(outer Context) { Await(outer, never) })},
		{"Receive", inGo(func(outer Context) { GetSignalChannel(outer, "go").Receive(outer, nil) })},
		{"Select", inGo(func(outer Context) {
			NewSelector(outer).AddReceive(GetSignalChannel(outer, "go"), func(SignalChannel) {}).Select(outer)
		})},
		{"WithCancel", inGo(func(outer Context) {
			child, cancel := WithCancel(outer)
			defer cancel()
			_ = Sleep(child, time.Hour)
		})},
		{"finished coroutine", func(ctx Context) {
			var inner Context
			Go(ctx, func(c Context) { inner = c })
			Await(ctx, func() bool { return inner.co != nil })
			_ = Sleep(inner, time.Hour)
		}},
		{"defer while the replay closes", func(ctx Context) {
			Go(ctx, func(c Context) {
				defer func() { _ = Sleep(ctx, time.Hour) }()
				Await(c, never)
			})
			Go(ctx, func(Context) { Await(ctx, never) })
			Await(ctx, never)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := runtime.NumGoroutine()
			def := workflowDef{run: func(ctx Context, _ json.RawMessage) (json.RawMessage, error) {
				tc.run(ctx)
				return nil, nil
			}}
			req, failure := replayWithin(t, def, &api.WorkflowTask{TaskNumber: 1})
			if req != nil || failure == nil || failure.Type != "Panic" ||
				!strings.Contains(failure.Message, "use the context passed to the function") {
				t.Fatalf("replay = %+v, %+v, want the panic about the context", req, failure)
			}
			waitForGoroutines(t, before)
		})
	}
}

func TestNestedGoWithOwnContext(t *testing.T) {
	before := runtime.NumGoroutine()
	def := workflowDef{run: func(ctx Context, _ json.RawMessage) (json.RawMessage, error) {
		var order []string
		Go(ctx, func(ctx Context) {
			Go(ctx, func(ctx Context) {
				child, cancel := WithCancel(ctx)
				defer cancel()
				Await(child, func() bool { return len(order) == 1 })
				order = append(order, "inner")
			})
			order = append(order, "middle")
			Await(ctx, func() bool { return len(order) == 2 })
			order = append(order, "middle again")
		})
		Await(ctx, func() bool { return len(order) == 3 })
		return json.Marshal(order)
	}}
	req, failure := replayWithin(t, def, &api.WorkflowTask{TaskNumber: 1})
	if failure != nil {
		t.Fatal(failure)
	}
	out, _ := json.Marshal(req)
	if !strings.Contains(string(out), `["middle","inner","middle again"]`) {
		t.Fatalf("unexpected completion: %s", out)
	}
	waitForGoroutines(t, before)
}
