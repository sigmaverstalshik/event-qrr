package handler

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/yourname/event-qr/ticket-svc/internal/model"
	"github.com/yourname/event-qr/ticket-svc/internal/repository"
	"github.com/yourname/event-qr/ticket-svc/internal/service"
)

type TicketHandler struct {
	repo *repository.TicketRepository
	qr   *service.QRService
}

func NewTicketHandler(db *sql.DB, qrSecret string) *TicketHandler {
	return &TicketHandler{
		repo: repository.NewTicketRepository(db),
		qr:   service.NewQRService(qrSecret),
	}
}

type createTicketRequest struct {
	EventID     string `json:"event_id"`
	HolderName  string `json:"holder_name"`
	HolderEmail string `json:"holder_email"`
	TicketType  string `json:"ticket_type"`
}

func (h *TicketHandler) CreateTicket(w http.ResponseWriter, r *http.Request) {
	var req createTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.EventID == "" || req.HolderEmail == "" {
		writeError(w, http.StatusBadRequest, "event_id and holder_email are required")
		return
	}
	if req.TicketType == "" {
		req.TicketType = "general"
	}

	ticketID := uuid.New().String()
	ticket := &model.Ticket{
		ID:          ticketID,
		EventID:     req.EventID,
		HolderName:  req.HolderName,
		HolderEmail: req.HolderEmail,
		TicketType:  req.TicketType,
		Status:      "issued",
		QRToken:     h.qr.GenerateToken(ticketID, req.EventID),
		IssuedAt:    time.Now(),
	}

	if err := h.repo.Create(ticket); err != nil {
		log.Printf("ERROR create ticket: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to create ticket")
		return
	}

	writeJSON(w, http.StatusCreated, ticket)
}

type scanRequest struct {
	Token         string `json:"token"`
	ScannerUserID string `json:"scanner_user_id"`
	EventID       string `json:"event_id"`
}

func (h *TicketHandler) ScanTicket(w http.ResponseWriter, r *http.Request) {
	var req scanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	scannerIP := r.RemoteAddr

	ticketID, tokenEventID, err := h.qr.ValidateToken(req.Token)
	if err != nil {
		h.repo.LogScanAttempt("", req.ScannerUserID, req.EventID, req.Token, "invalid_signature", scannerIP)
		writeJSON(w, http.StatusOK, model.ScanResult{Result: "invalid_signature", Message: "QR код недействителен"})
		return
	}

	if req.EventID != "" && tokenEventID != req.EventID {
		h.repo.LogScanAttempt(ticketID, req.ScannerUserID, req.EventID, req.Token, "wrong_event", scannerIP)
		writeJSON(w, http.StatusOK, model.ScanResult{Result: "wrong_event", Message: "Билет предназначен для другого мероприятия"})
		return
	}

	ticket, err := h.repo.GetByID(ticketID)
	if err != nil {
		log.Printf("ERROR get ticket %s: %v", ticketID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if ticket == nil {
		h.repo.LogScanAttempt(ticketID, req.ScannerUserID, req.EventID, req.Token, "ticket_not_found", scannerIP)
		writeJSON(w, http.StatusOK, model.ScanResult{Result: "ticket_not_found", Message: "Билет не найден"})
		return
	}

	if ticket.Status == "cancelled" {
		h.repo.LogScanAttempt(ticketID, req.ScannerUserID, req.EventID, req.Token, "cancelled", scannerIP)
		writeJSON(w, http.StatusOK, model.ScanResult{Result: "cancelled", Message: "Билет аннулирован"})
		return
	}

	if ticket.Status == "scanned" {
		h.repo.LogScanAttempt(ticketID, req.ScannerUserID, req.EventID, req.Token, "already_scanned", scannerIP)
		writeJSON(w, http.StatusOK, model.ScanResult{Result: "already_scanned", TicketID: ticket.ID, HolderName: ticket.HolderName, HolderEmail: ticket.HolderEmail, Message: "Билет уже был отсканирован"})
		return
	}

	marked, err := h.repo.MarkScanned(ticketID)
	if err != nil {
		log.Printf("ERROR mark scanned %s: %v", ticketID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !marked {
		h.repo.LogScanAttempt(ticketID, req.ScannerUserID, req.EventID, req.Token, "already_scanned", scannerIP)
		writeJSON(w, http.StatusOK, model.ScanResult{Result: "already_scanned", Message: "Билет уже был отсканирован"})
		return
	}

	h.repo.LogScanAttempt(ticketID, req.ScannerUserID, req.EventID, req.Token, "valid", scannerIP)
	writeJSON(w, http.StatusOK, model.ScanResult{
		Result:      "valid",
		TicketID:    ticket.ID,
		HolderName:  ticket.HolderName,
		HolderEmail: ticket.HolderEmail,
		EventID:     ticket.EventID,
		TicketType:  ticket.TicketType,
		Message:     "Вход разрешён",
	})
}

func (h *TicketHandler) GetTicket(w http.ResponseWriter, r *http.Request) {
	ticketID := r.PathValue("id")
	if ticketID == "" {
		writeError(w, http.StatusBadRequest, "ticket id required")
		return
	}
	ticket, err := h.repo.GetByID(ticketID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if ticket == nil {
		writeError(w, http.StatusNotFound, "ticket not found")
		return
	}
	writeJSON(w, http.StatusOK, ticket)
}

func (h *TicketHandler) GetEventStats(w http.ResponseWriter, r *http.Request) {
	eventID := r.PathValue("id")
	if eventID == "" {
		writeError(w, http.StatusBadRequest, "event id required")
		return
	}
	stats, err := h.repo.GetEventStats(eventID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
