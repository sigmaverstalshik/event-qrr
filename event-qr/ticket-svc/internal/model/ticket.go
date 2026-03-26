package model

import "time"

type Ticket struct {
	ID          string     `json:"id"`
	EventID     string     `json:"event_id"`
	HolderName  string     `json:"holder_name"`
	HolderEmail string     `json:"holder_email"`
	TicketType  string     `json:"ticket_type"`
	Status      string     `json:"status"`
	QRToken     string     `json:"qr_token"`
	PDFPath     string     `json:"pdf_path,omitempty"`
	IssuedAt    time.Time  `json:"issued_at"`
	ScannedAt   *time.Time `json:"scanned_at,omitempty"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`
}

type ScanResult struct {
	Result      string `json:"result"`
	TicketID    string `json:"ticket_id,omitempty"`
	HolderName  string `json:"holder_name,omitempty"`
	HolderEmail string `json:"holder_email,omitempty"`
	EventID     string `json:"event_id,omitempty"`
	TicketType  string `json:"ticket_type,omitempty"`
	Message     string `json:"message"`
}
