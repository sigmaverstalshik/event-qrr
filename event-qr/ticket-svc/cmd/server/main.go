package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/yourname/event-qr/ticket-svc/internal/handler"
	_ "github.com/lib/pq"
)

func main() {
	port     := getEnv("PORT", "8081")
	dbURL    := getEnv("DATABASE_URL", "postgres://eventqr:secret@localhost:5432/eventqr?sslmode=disable")
	qrSecret := getEnv("QR_SECRET", "changeme_qr_secret")

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("FATAL cannot open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("FATAL cannot connect to db: %v", err)
	}
	log.Println("INFO connected to PostgreSQL")

	h := handler.NewTicketHandler(db, qrSecret)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /tickets",          h.CreateTicket)
	mux.HandleFunc("POST /scan",             h.ScanTicket)
	mux.HandleFunc("GET /tickets/{id}",      h.GetTicket)
	mux.HandleFunc("GET /events/{id}/stats", h.GetEventStats)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})

	log.Printf("INFO ticket-svc listening on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("FATAL server error: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
