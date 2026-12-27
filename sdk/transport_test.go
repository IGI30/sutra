package sutra

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const testAPIKey = "sutra_test_secret"

// A context error keeps the reason the last attempt failed.
func TestCallErrorKeepsLastFailure(t *testing.T) {
	unavailable := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"code":"UNAVAILABLE","message":"database is down"}`))
	}
	// Answers 503 once, then does not answer until the caller gives up.
	var calls atomic.Int32
	hangs := func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			unavailable(w, r)
			return
		}
		<-r.Context().Done()
	}
	neverAnswers := func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }

	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc // nil = the listener is closed
		cancel  bool             // the caller cancels instead of a deadline passing
		cause   string           // the message must name this
		status  int              // the *APIError status, 0 = none
	}{
		{name: "always 503", handler: unavailable, cause: "database is down", status: 503},
		{name: "closed listener", cause: "connect"},
		{name: "caller cancels", handler: unavailable, cancel: true, cause: "database is down", status: 503},
		{name: "ends during a later request", handler: hangs, cause: "database is down", status: 503},
		{name: "ends during the first request", handler: neverAnswers},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			if tc.handler == nil {
				srv.Close()
			}
			c, err := NewClient(ClientOptions{URL: srv.URL, APIKey: testAPIKey})
			if err != nil {
				t.Fatal(err)
			}
			want := context.DeadlineExceeded
			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			if tc.cancel {
				want = context.Canceled
				ctx, cancel = context.WithCancel(context.Background())
				time.AfterFunc(500*time.Millisecond, cancel)
			}
			defer cancel()

			_, err = c.Describe(ctx, "order-1", "")

			if !errors.Is(err, want) {
				t.Fatalf("errors.Is(%v, %v) = false", err, want)
			}
			msg := err.Error()
			if strings.Count(msg, want.Error()) != 1 || !strings.Contains(msg, tc.cause) || strings.Contains(msg, testAPIKey) {
				t.Errorf("message %q: want %q once, the cause %q and no API key", msg, want, tc.cause)
			}
			var apiErr *APIError
			if errors.As(err, &apiErr) != (tc.status != 0) || apiErr != nil && apiErr.Status != tc.status {
				t.Errorf("APIError = %v, want status %d", apiErr, tc.status)
			}
		})
	}
}
