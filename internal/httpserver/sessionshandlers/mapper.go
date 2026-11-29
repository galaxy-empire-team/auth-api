package sessionshandlers

import "github.com/galaxy-empire-team/auth-api/internal/models"

func toSessionResponse(sessions []models.Session) []SessionResponse {
	resp := make([]SessionResponse, 0, len(sessions))
	for _, session := range sessions {
		resp = append(resp, SessionResponse{
			Name:      session.Name,
			StartedAt: session.StartedAt,
			URL:       session.URL,
		})
	}
	return resp
}
