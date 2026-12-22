package models

import "time"

type Player struct {
	ID      string `gorm:"primaryKey;type:uuid"`
	Name    string `json:"name"`
	Records []*Record
	// NameCheckedAt is when the name was last looked up on Trackmania, where
	// players can rename themselves. Nil means not since this was tracked.
	NameCheckedAt *time.Time `gorm:"index" json:"-"`
}
