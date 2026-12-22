package pause

import (
	"errors"
	"time"

	"github.com/the-clothing-loop/website/server/sharedtypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvalid   = errors.New("invalid combination of pause fields")
	ErrForbidden = errors.New("only the user or a root admin may change a general pause")
)

// Apply runs inside the user update transaction. The caller authenticates the
// actor and checks their right to manage the selected Loop.
func Apply(tx *gorm.DB, userID, chainID uint, self, root bool, body sharedtypes.UserUpdateRequest, now time.Time) error {
	loop, until := body.ChainPaused, body.PausedUntil
	if loop == nil && until == nil {
		return nil
	}
	if loop != nil {
		// Mobile clients also send a past end date when resuming just one Loop.
		if chainID == 0 || (until != nil && (*loop || until.After(now))) {
			return ErrInvalid
		}
	} else {
		if !self && !root {
			return ErrForbidden
		}
		if body.ChainUID != "" {
			return ErrInvalid
		}
	}

	// Serialize scoped and global updates in the same order, user first.
	var user sharedtypes.User
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id", "paused_until").First(&user, userID).Error; err != nil {
		return err
	}
	if loop != nil {
		var m sharedtypes.UserChain
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND chain_id = ?", userID, chainID).First(&m).Error; err != nil {
			return err
		}
		if *loop && m.IsPaused {
			return nil
		}
		var start *time.Time
		if *loop {
			start = &now
		}
		return tx.Model(&m).Updates(map[string]any{
			"is_paused": *loop, "paused_at": start, "pause_start_confirmed": *loop,
		}).Error
	}

	changes := map[string]any{}
	if until.After(now) {
		changes["paused_until"] = until.UTC()
		if !Active(false, user.PausedUntil, now) {
			changes["paused_at"] = now
		}
	} else {
		changes["paused_at"], changes["paused_until"] = nil, nil
		// Only an explicit self resume-all clears individual Loop pauses.
		if self {
			if err := tx.Model(&sharedtypes.UserChain{}).Where("user_id = ?", userID).Updates(map[string]any{
				"is_paused": false, "paused_at": nil, "pause_start_confirmed": false,
			}).Error; err != nil {
				return err
			}
		}
	}
	return tx.Model(&user).Updates(changes).Error
}
