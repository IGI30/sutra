package store

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestDBChildRunsLeaveOutPayloads(t *testing.T) {
	db := openTestDB(t, "store")
	ctx := context.Background()
	parent, child := uuid.New(), uuid.New()
	ns := "children-" + parent.String()
	if _, err := db.Pool.Exec(ctx, `INSERT INTO runs (run_id, ns, workflow_id, workflow_type, queue, status, input, result, parent_run_id)
		VALUES ($1, $3, 'parent', 'T', 'q', 'RUNNING', '\x01', NULL, NULL),
		       ($2, $3, 'child', 'T', 'q', 'COMPLETED', '\x01', '\x02', $1)`, parent, child, ns); err != nil {
		t.Fatal(err)
	}
	rows, err := db.ChildRuns(ctx, parent)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].RunID != child || rows[0].Status != "COMPLETED" {
		t.Fatalf("children = %+v, want the one child", rows)
	}
	if rows[0].Input != nil || rows[0].Result != nil {
		t.Errorf("input = %x, result = %x, want neither", rows[0].Input, rows[0].Result)
	}
}
