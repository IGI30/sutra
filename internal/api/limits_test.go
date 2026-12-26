package api

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/debrajrout/sutra/sdk/api"
)

func TestValidateQueueLimits(t *testing.T) {
	n := func(v int) *int { return &v }
	rate := func(v float64) *float64 { return &v }
	tests := []struct {
		name  string
		q     api.QueueSettings
		field string // named by the message; empty = accepted
	}{
		{"no limits", api.QueueSettings{}, ""},
		{"max_running 0", api.QueueSettings{MaxRunning: n(0)}, ""},
		{"max_running at the column maximum", api.QueueSettings{MaxRunning: n(math.MaxInt32)}, ""},
		{"max_running above the column maximum", api.QueueSettings{MaxRunning: n(math.MaxInt32 + 1)}, "max_running"},
		{"max_running negative", api.QueueSettings{MaxRunning: n(-1)}, "max_running"},
		{"burst 0 is stored as 1", api.QueueSettings{Burst: 0}, ""},
		{"burst negative is stored as 1", api.QueueSettings{Burst: -5}, ""},
		{"burst at the column maximum", api.QueueSettings{Burst: math.MaxInt32}, ""},
		{"burst above the column maximum", api.QueueSettings{Burst: math.MaxInt32 + 1}, "burst"},
		{"max_rate positive", api.QueueSettings{MaxRate: rate(0.5)}, ""},
		{"max_rate 0", api.QueueSettings{MaxRate: rate(0)}, "max_rate"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := validateQueueLimits(tt.q)
			if tt.field == "" && msg != "" {
				t.Fatalf("refused: %s", msg)
			}
			if tt.field != "" && !strings.HasPrefix(msg, tt.field+" ") {
				t.Fatalf("message %q does not name %s", msg, tt.field)
			}
		})
	}
}

func TestApplyQueuePatch(t *testing.T) {
	const stored = `{"name":"q","max_running":3,"max_rate":2.5,"burst":4,"paused":false}`
	tests := []struct {
		name, patch, want string // want is the result, or part of the refusal
	}{
		{"nothing sent", `{}`, stored},
		{"one field", `{"paused":true}`, `{"name":"q","max_running":3,"max_rate":2.5,"burst":4,"paused":true}`},
		{"every field", `{"paused":true,"max_rate":5,"max_running":0,"burst":9}`, `{"name":"q","max_running":0,"max_rate":5,"burst":9,"paused":true}`},
		{"null clears a limit", `{"max_rate":null,"max_running":null}`, `{"name":"q","max_running":null,"max_rate":null,"burst":4,"paused":false}`},
		{"unknown field", `{"max_runing":1}`, "unknown field max_runing"},
		{"wrong type", `{"max_running":"3"}`, "max_running: "},
		{"out of range", `{"max_rate":0}`, "max_rate must "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var q, want api.QueueSettings
			var patch map[string]json.RawMessage
			for _, in := range []struct {
				text string
				into any
			}{{stored, &q}, {tt.patch, &patch}} {
				if err := json.Unmarshal([]byte(in.text), in.into); err != nil {
					t.Fatal(err)
				}
			}
			err := applyQueuePatch(&q, patch)
			if json.Unmarshal([]byte(tt.want), &want) != nil {
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Fatalf("got error %v, want %q", err, tt.want)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(q, want) {
				t.Fatalf("got %+v (%v), want %+v", q, err, want)
			}
		})
	}
}
