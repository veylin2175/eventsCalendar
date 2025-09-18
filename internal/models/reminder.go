package models

import "time"

type Reminder struct {
	EventID  int64
	UserID   int64
	Date     time.Time
	Text     string
	RemindAt time.Time
}
