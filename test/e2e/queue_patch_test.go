//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/debrajrout/sutra/sdk/api"
)

// PATCH changes only the fields sent, also when two requests for one queue overlap.
func TestOverlappingQueuePatchesKeepBothChanges(t *testing.T) {
	base := "/api/v1/namespaces/default/queues/" + uniq(t)
	patch := func(path string, body any) (api.QueueSettings, error) {
		var q api.QueueSettings
		status, reply, err := callAPI(t.Context(), sutraURL, http.MethodPatch, path, adminKey, body)
		if err != nil {
			return q, err
		}
		if status != http.StatusOK {
			return q, fmt.Errorf("PATCH %v: %d %s", body, status, reply)
		}
		return q, json.Unmarshal(reply, &q)
	}
	for _, existing := range []bool{false, true} {
		for round := range 40 {
			path := fmt.Sprintf("%s-%v-%d", base, existing, round)
			if existing {
				if status, reply := call(t, http.MethodPut, path, adminKey, map[string]any{}); status != http.StatusOK {
					t.Fatalf("PUT: %d %s", status, reply)
				}
			}
			errs := make(chan error, 2)
			for _, body := range []map[string]any{{"paused": true}, {"max_rate": 5}} {
				go func() { _, err := patch(path, body); errs <- err }()
			}
			for range 2 {
				if err := <-errs; err != nil {
					t.Fatal(err)
				}
			}
			q, err := patch(path, map[string]any{}) // changes nothing, replies with what is stored
			if err != nil {
				t.Fatal(err)
			}
			if !q.Paused || q.MaxRate == nil || *q.MaxRate != 5 {
				t.Fatalf("existing=%v round %d lost a change: %+v", existing, round, q)
			}
			if q, err = patch(path, map[string]any{"max_rate": nil}); err != nil || q.MaxRate != nil || !q.Paused {
				t.Fatalf("null must clear only that limit: %+v (%v)", q, err)
			}
		}
	}
}
