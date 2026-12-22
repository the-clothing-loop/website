package pause

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/the-clothing-loop/website/server/sharedtypes"
)

func TestStatus(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	before, earlier, after := now.Add(-time.Hour), now.Add(-2*time.Hour), now.Add(time.Hour)
	far := now.AddDate(20, 0, 0)
	for _, tc := range []struct {
		name         string
		loop         *time.Time
		start, until *time.Time
		scope        string
		since, end   *time.Time
	}{
		{"active", nil, nil, nil, "", nil, nil},
		{"expired", nil, &earlier, &before, "", nil, nil},
		{"end is exclusive", nil, &before, &now, "", nil, nil},
		{"loop after expiry", &before, &earlier, &now, "loop", &before, nil},
		{"loop only", &before, nil, nil, "loop", &before, nil},
		{"scheduled", nil, &before, &after, "general", &before, &after},
		{"indefinite", nil, &before, &far, "general", &before, nil},
		{"legacy", nil, nil, &after, "general", nil, &after},
		{"general first", &before, &earlier, &after, "both", &earlier, nil},
		{"loop first", &earlier, &before, &far, "both", &earlier, nil},
		{"unknown general start", &before, nil, &after, "both", nil, nil},
		{"invalid loop start", &after, &before, &far, "both", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := sharedtypes.UserChain{IsPaused: tc.loop != nil, PausedAt: tc.loop, PauseStartConfirmed: true}
			got := Status(m, tc.start, tc.until, now)
			require.Equal(t, tc.scope != "", got.Active)
			if tc.scope == "" {
				require.Nil(t, got.Scope)
			} else {
				require.Equal(t, &tc.scope, got.Scope)
			}
			require.Equal(t, tc.since, got.Since)
			require.Equal(t, tc.end, got.Until)
			require.Equal(t, got.Active && tc.end == nil, got.Indefinite)
		})
	}
	m := sharedtypes.UserChain{IsPaused: true, PausedAt: &before}
	require.Nil(t, Status(m, nil, nil, now).Since, "a backfill is not a confirmed start")
}

func TestRejectAmbiguousPauseRequests(t *testing.T) {
	now := time.Now()
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	on, off := true, false
	for _, tc := range []struct {
		name  string
		id    uint
		loop  *bool
		until *time.Time
	}{
		{"missing Loop", 0, &on, nil},
		{"pause and resume", 1, &on, &past},
		{"resume and extend", 1, &off, &future},
		{"two scopes", 1, &on, &future},
		{"ambiguous resume", 1, nil, &past},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := sharedtypes.UserUpdateRequest{ChainPaused: tc.loop, PausedUntil: tc.until}
			if tc.id != 0 {
				body.ChainUID = "loop"
			}
			require.ErrorIs(t, Apply(nil, 1, tc.id, true, false, body, now), ErrInvalid)
		})
	}
}
