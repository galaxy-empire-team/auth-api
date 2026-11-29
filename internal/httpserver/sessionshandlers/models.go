package sessionshandlers

import "time"

type SessionResponse struct {
	Name      string    `json:"name"`
	StartedAt time.Time `json:"startedAt"`
	URL       string    `json:"url"`
}

type ErrorResponse struct {
	Err string `json:"err"`
}
