// Package pause defines the effective pause for a user in a particular Loop.
package pause

import (
	"time"

	"github.com/the-clothing-loop/website/server/sharedtypes"
)

func Active(loop bool, until *time.Time, now time.Time) bool {
	return loop || (until != nil && until.After(now))
}

func Status(m sharedtypes.UserChain, start, until *time.Time, now time.Time) *sharedtypes.PauseStatus {
	s := &sharedtypes.PauseStatus{Active: Active(m.IsPaused, until, now)}
	if !s.Active {
		return s
	}

	general := Active(false, until, now)
	scope := "general"
	if m.IsPaused {
		scope = "loop"
		if general {
			scope = "both"
		}
	}
	s.Scope = &scope
	// Both installed apps encode indefinite pauses with a far-future year.
	s.Indefinite = m.IsPaused || until.UTC().Year() >= now.UTC().Year()+20
	if !s.Indefinite {
		s.Until = until
	}

	if general {
		if start == nil || start.IsZero() || start.After(now) {
			return s
		}
		s.Since = start
	}
	if m.IsPaused {
		if !m.PauseStartConfirmed || m.PausedAt == nil || m.PausedAt.IsZero() || m.PausedAt.After(now) {
			s.Since = nil
		} else if s.Since == nil || m.PausedAt.Before(*s.Since) {
			s.Since = m.PausedAt
		}
	}
	return s
}
