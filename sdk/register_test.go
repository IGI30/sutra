package sutra

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func noopWorkflow(Context, string) (string, error)         { return "", nil }
func noopActivity(context.Context, string) (string, error) { return "", nil }

func registerWorker(t *testing.T, log *slog.Logger) *Worker {
	t.Helper()
	c, err := NewClient(ClientOptions{URL: "http://127.0.0.1:1", APIKey: "k", Namespace: "ns"})
	if err != nil {
		t.Fatal(err)
	}
	return NewWorker(c, "orders", WorkerOptions{Logger: log})
}

// wantPanic runs f and checks that it panics with a message holding every part.
func wantPanic(t *testing.T, f func(), parts ...string) {
	t.Helper()
	defer func() {
		t.Helper()
		got := fmt.Sprint(recover())
		for _, part := range parts {
			if !strings.Contains(got, part) {
				t.Errorf("panic %q does not mention %q", got, part)
			}
		}
	}()
	f()
}

func TestRegisterSameNameTwice(t *testing.T) {
	w := registerWorker(t, slog.New(slog.DiscardHandler))
	RegisterWorkflow(w, "Order", noopWorkflow)
	RegisterActivity(w, "Order", noopActivity) // workflows and activities have their own names
	wantPanic(t, func() { RegisterWorkflow(w, "Order", noopWorkflow) }, `workflow "Order"`, "twice")
	wantPanic(t, func() { RegisterActivity(w, "Order", noopActivity) }, `activity "Order"`, "twice")

	r := NewReplayer()
	RegisterWorkflow(r, "Order", noopWorkflow)
	wantPanic(t, func() { RegisterWorkflow(r, "Order", noopWorkflow) }, `workflow "Order"`, "twice")

	other := registerWorker(t, slog.New(slog.DiscardHandler))
	RegisterWorkflow(other, "Order", noopWorkflow)
	RegisterActivity(other, "Order", noopActivity)
}

func TestRegisterAfterStart(t *testing.T) {
	w := registerWorker(t, slog.New(slog.DiscardHandler))
	RegisterWorkflow(w, "Order", noopWorkflow)
	w.Start()
	defer w.Stop()
	wantPanic(t, func() { RegisterWorkflow(w, "Refund", noopWorkflow) }, `workflow "Refund"`, "after", `"orders"`)
	wantPanic(t, func() { RegisterActivity(w, "Charge", noopActivity) }, `activity "Charge"`, "after", `"orders"`)
}

func TestStartWithNothingRegistered(t *testing.T) {
	var out strings.Builder
	w := registerWorker(t, slog.New(slog.NewTextHandler(&out, nil)))
	w.Start()
	w.Stop()
	if log := out.String(); !strings.Contains(log, "level=WARN") || !strings.Contains(log, "queue=orders") {
		t.Errorf("want a warning that names the queue, got %q", log)
	}

	out.Reset()
	w = registerWorker(t, slog.New(slog.NewTextHandler(&out, nil)))
	RegisterActivity(w, "Charge", noopActivity)
	w.Start()
	w.Stop()
	if log := out.String(); strings.Contains(log, "no workflows or activities") {
		t.Errorf("a worker with an activity must not warn, got %q", log)
	}
}
