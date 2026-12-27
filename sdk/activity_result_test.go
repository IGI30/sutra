package sutra

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/debrajrout/sutra/sdk/api"
)

func TestActivityResultRejection(t *testing.T) {
	const base = "/api/v1/namespaces/team/activity-tasks/42/"
	task := &api.ActivityTask{TaskID: 42, LeaseToken: "attempt-token"}
	for _, tc := range []struct {
		name         string
		status       int
		code         string
		want         []string
		failureType  string
		nonRetryable bool
	}{
		{"oversized", 413, "PAYLOAD_TOO_LARGE", []string{"complete", "fail"}, "ActivityResultTooLarge", true},
		{"proxy rejects size", 413, "", []string{"complete", "fail"}, "ActivityResultTooLarge", true},
		{"bad request", 400, "BAD_REQUEST", []string{"complete", "fail"}, "ActivityResultRejected", false},
		{"lost lease", 409, "LEASE_LOST", []string{"complete"}, "", false},
		{"unauthorized", 401, "UNAUTHENTICATED", []string{"complete"}, "", false},
		{"forbidden", 403, "PERMISSION_DENIED", []string{"complete"}, "", false},
		{"temporary", 503, "UNAVAILABLE", []string{"complete", "complete"}, "", false},
		{"success", 200, "", []string{"complete"}, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var calls []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				calls = append(calls, strings.TrimPrefix(r.URL.Path, base))
				if r.Method != http.MethodPost {
					t.Errorf("method = %s", r.Method)
				}
				switch r.URL.Path {
				case base + "complete":
					var req api.CompleteActivityRequest
					if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.LeaseToken != task.LeaseToken || string(req.Output) != "42" {
						t.Errorf("completion = %+v, err = %v", req, err)
					}
					if len(calls) == 1 && tc.status != 200 {
						if tc.code == "" {
							http.Error(w, "private response text", tc.status)
						} else {
							w.WriteHeader(tc.status)
							_ = json.NewEncoder(w).Encode(api.APIError{Code: tc.code, Message: "private response text"})
						}
					}
				case base + "fail":
					var req api.FailActivityRequest
					if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
						t.Error(err)
					}
					if req.LeaseToken != task.LeaseToken || req.Error.Type != tc.failureType || req.Error.NonRetryable != tc.nonRetryable {
						t.Errorf("failure = %+v", req)
					}
					if req.Error.Message == "" || !strings.Contains(req.Error.Message, tc.code) || strings.Contains(req.Error.Message, "private response text") {
						t.Errorf("unexpected failure message %q", req.Error.Message)
					}
				default:
					t.Errorf("unexpected path %q", r.URL.Path)
				}
			}))
			defer server.Close()
			c, err := NewClient(ClientOptions{URL: server.URL, Namespace: "team", RetryFor: 2 * time.Second})
			if err != nil {
				t.Fatal(err)
			}
			NewWorker(c, "q", WorkerOptions{}).finishActivity(t.Context(), task, json.RawMessage("42"), nil)
			mu.Lock()
			defer mu.Unlock()
			if !slices.Equal(calls, tc.want) {
				t.Fatalf("requests = %v, want %v", calls, tc.want)
			}
		})
	}
}
