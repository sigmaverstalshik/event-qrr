package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/yourname/event-qr/ticket-svc/internal/model"
)

type TicketRepository struct {
	db *sql.DB
}

func NewTicketRepository(db *sql.DB) *TicketRepository {
	return &TicketRepository{db: db}
}

func (r *TicketRepository) Create(t *model.Ticket) error {
	_, err := r.db.Exec(`
		INSERT INTO tickets (id, event_id, holder_name, holder_email, ticket_type, status, qr_token, issued_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, t.ID, t.EventID, t.HolderName, t.HolderEmail, t.TicketType, t.Status, t.QRToken, t.IssuedAt)
	return err
}

func (r *TicketRepository) GetByID(id string) (*model.Ticket, error) {
	t := &model.Ticket{}
	err := r.db.QueryRow(`
		SELECT id, event_id, holder_name, holder_email, ticket_type, status, qr_token, issued_at, scanned_at, cancelled_at
		FROM tickets WHERE id = $1
	`, id).Scan(&t.ID, &t.EventID, &t.HolderName, &t.HolderEmail, &t.TicketType, &t.Status, &t.QRToken, &t.IssuedAt, &t.ScannedAt, &t.CancelledAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return t, err
}

func (r *TicketRepository) MarkScanned(ticketID string) (bool, error) {
	// WHERE status = 'issued' защищает от двойного сканирования при race condition
	result, err := r.db.Exec(`
		UPDATE tickets SET status = 'scanned', scanned_at = $1
		WHERE id = $2 AND status = 'issued'
	`, time.Now(), ticketID)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows > 0, err
}

func (r *TicketRepository) LogScanAttempt(ticketID, scannerUserID, eventID, rawToken, result, scannerIP string) error {
	var ticketIDVal, scannerIDVal, eventIDVal interface{}
	if ticketID != "" { ticketIDVal = ticketID }
	if scannerUserID != "" { scannerIDVal = scannerUserID }
	if eventID != "" { eventIDVal = eventID }

	_, err := r.db.Exec(`
		INSERT INTO scan_attempts (ticket_id, scanner_user_id, event_id, raw_token, result, scanner_ip)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, ticketIDVal, scannerIDVal, eventIDVal, rawToken, result, scannerIP)
	return err
}

func (r *TicketRepository) GetEventStats(eventID string) (map[string]int, error) {
	rows, err := r.db.Query(`SELECT status, COUNT(*) FROM tickets WHERE event_id = $1 GROUP BY status`, eventID)
	if err != nil {
		return nil, fmt.Errorf("query stats: %w", err)
	}
	defer rows.Close()

	stats := map[string]int{"issued": 0, "scanned": 0, "cancelled": 0}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		stats[status] = count
	}
	return stats, nil
}
