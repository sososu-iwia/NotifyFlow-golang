package idempotency

import (
	"database/sql"
	"log"
	"time"
)

// Store is the port for checking and recording processed event IDs.
// Using an interface allows swapping the implementation (e.g. Redis) later.
type Store interface {
	IsProcessed(eventID string) bool
	MarkProcessed(eventID string) error
}

type postgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) Store {
	return &postgresStore{db: db}
}

// IsProcessed returns true if the event_id has already been handled.
func (s *postgresStore) IsProcessed(eventID string) bool {
	var exists bool
	err := s.db.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM processed_events WHERE event_id = $1)`,
		eventID,
	).Scan(&exists)
	if err != nil {
		log.Printf("[NotificationService] idempotency check error: %v", err)
		// On error we return false so the message is processed rather than
		// silently dropped.
		return false
	}
	return exists
}

// MarkProcessed inserts event_id into the store.
// ON CONFLICT DO NOTHING makes the operation safe to call more than once.
func (s *postgresStore) MarkProcessed(eventID string) error {
	_, err := s.db.Exec(
		`INSERT INTO processed_events (event_id, processed_at)
		 VALUES ($1, $2)
		 ON CONFLICT (event_id) DO NOTHING`,
		eventID, time.Now(),
	)
	return err
}
