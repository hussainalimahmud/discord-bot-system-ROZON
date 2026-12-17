package models

import "time"

type Reminder struct {
	ID        int
	UserID    string
	ChannelID string
	Task      string
	Time      time.Time
	IsPublic  bool
}
