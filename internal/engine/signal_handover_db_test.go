package engine

import (
	"context"
	"testing"
	"time"

	"github.com/debrajrout/sutra/internal/store"
	"github.com/debrajrout/sutra/sdk/api"
)

// A signal can arrive while a run is continuing as new. It waits for the old run's
// lock, and must then reach the new run instead of reporting that nothing is running.
func TestSignalDuringContinueAsNewDB(t *testing.T) {
	e := openScheduleTestEngine(t)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	first, err := e.StartWorkflow(ctx, "tenant", api.StartWorkflowRequest{WorkflowID: "counter", WorkflowType: "Counter", Queue: "q"})
	if err != nil {
		t.Fatal(err)
	}
	handover, err := e.DB.Pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer handover.Rollback(context.Background()) //nolint:errcheck
	if _, err := handover.Exec(ctx, `UPDATE runs SET status = 'CONTINUED_AS_NEW', closed_at = now() WHERE run_id = $1`, first.RunID); err != nil {
		t.Fatal(err)
	}
	next := store.NewID()
	if _, err := handover.Exec(ctx, `INSERT INTO runs (run_id, ns, workflow_id, workflow_type, queue, status, continued_from)
		VALUES ($1, 'tenant', 'counter', 'Counter', 'q', 'RUNNING', $2)`, next, first.RunID); err != nil {
		t.Fatal(err)
	}

	sent := make(chan error, 1)
	go func() { sent <- e.Signal(ctx, "tenant", "counter", "", api.SignalRequest{Name: "add"}) }()
	for waiting := false; !waiting; time.Sleep(10 * time.Millisecond) {
		if err := e.DB.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock')`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
	}
	if err := handover.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-sent; err != nil {
		t.Fatalf("signal during the handover: %v", err)
	}
	var stored int
	if err := e.DB.Pool.QueryRow(ctx, `SELECT count(*) FROM signals WHERE run_id = $1`, next).Scan(&stored); err != nil || stored != 1 {
		t.Fatalf("new run has %d signals, want 1 (%v)", stored, err)
	}
}
