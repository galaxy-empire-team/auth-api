package session

import (
	"context"
	"fmt"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func (s *SessionStorage) GetSessions(ctx context.Context) ([]models.Session, error) {
	const getSessionsQuery = `
		SELECT
			session_name,
			url,
			start_at,
			finished_at
		FROM sessions.sessions
	`

	rows, err := s.DB.Query(ctx, getSessionsQuery)
	if err != nil {
		return nil, fmt.Errorf("DB.Query(): %w", err)
	}
	defer rows.Close()

	sessions := make([]models.Session, 0)
	for rows.Next() {
		var session models.Session
		err := rows.Scan(
			&session.Name,
			&session.URL,
			&session.StartedAt,
			&session.FinishedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("rows.Scan(): %w", err)
		}

		sessions = append(sessions, session)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows.Err(): %w", err)
	}

	return sessions, nil
}
