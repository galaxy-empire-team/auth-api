package models

import "time"

type Session struct {
	Name       string
	StartedAt  time.Time
	FinishedAt *time.Time
	URL        string
}
