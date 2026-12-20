package sharedtypes

import "time"

type UserChain struct {
	ID                         uint       `json:"-"`
	UserID                     uint       `json:"-" gorm:"index"`
	UserUID                    string     `json:"user_uid" gorm:"-:migration;<-:false"`
	ChainID                    uint       `json:"-"`
	ChainUID                   string     `json:"chain_uid" gorm:"-:migration;<-:false"`
	IsChainAdmin               bool       `json:"is_chain_admin"`
	IsChainWarden              bool       `json:"is_chain_warden"`
	CreatedAt                  time.Time  `json:"created_at"`
	IsApproved                 bool       `json:"is_approved"`
	LastNotifiedIsUnapprovedAt *time.Time `json:"-"`
	RouteOrder                 int        `json:"-"`
	IsPaused                   bool       `json:"is_paused"`
	PausedAt                   *time.Time `json:"paused_at,omitempty"`
	// Legacy paused_at values can be migration backfills. Only new starts are confirmed.
	PauseStartConfirmed bool         `json:"-" gorm:"default:false"`
	Pause               *PauseStatus `json:"pause,omitempty" gorm:"-"`
	Note                *string      `json:"-" gorm:"->:false;<-:create"`
	Bags                []Bag        `json:"-"`
	Bulky               []BulkyItem  `json:"-"`
}

// PauseStatus describes the active sources for one membership at response time.
type PauseStatus struct {
	Active     bool       `json:"active"`
	Scope      *string    `json:"scope"`
	Since      *time.Time `json:"since"`
	Until      *time.Time `json:"until"`
	Indefinite bool       `json:"indefinite"`
}
