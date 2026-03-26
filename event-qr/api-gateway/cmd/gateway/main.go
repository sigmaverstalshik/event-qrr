package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type config struct {
	Port         string
	JWTSecret    string
	TicketSvcURL string
	AdminSvcURL  string
}

func loadConfig() config {
	return config{
		Port:         getEnv("PORT", "8080"),
		JWTSecret:    getEnv("JWT_SECRET", "devsecret123"),
		TicketSvcURL: getEnv("TICKET_SVC_URL", "http://localhost:8081"),
		AdminSvcURL:  getEnv("ADMIN_SVC_URL", "http://localhost:8000"),
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func jwtMiddleware(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, `{"error":"missing token"}`, http.StatusUnauthorized)
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		}, jwt.WithValidMethods([]string{"HS256"}))

		if err != nil || !token.Valid {
			http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, `{"error":"invalid claims"}`, http.StatusUnauthorized)
			return
		}

		role, _   := claims["role"].(string)
		userID, _ := claims["sub"].(string)
		r.Header.Set("X-User-Role", role)
		r.Header.Set("X-User-ID", userID)

		next.ServeHTTP(w, r)
	})
}

func requireRole(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userRole := r.Header.Get("X-User-Role")
		if userRole != role && userRole != "admin" {
			http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func newProxy(target string) http.Handler {
	targetURL, err := url.Parse(target)
	if err != nil {
		log.Fatalf("FATAL invalid proxy target %s: %v", target, err)
	}
	return httputil.NewSingleHostReverseProxy(targetURL)
}

func authHandler(secret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.URL.Query().Get("role")
		if role == "" {
			role = "admin"
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub":  "dev-user-001",
			"role": role,
			"exp":  time.Now().Add(24 * time.Hour).Unix(),
		})

		tokenStr, err := token.SignedString([]byte(secret))
		if err != nil {
			http.Error(w, `{"error":"token generation failed"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"token":"` + tokenStr + `"}`))
	}
}

func main() {
	cfg := loadConfig()

	ticketProxy := newProxy(cfg.TicketSvcURL)
	adminProxy  := newProxy(cfg.AdminSvcURL)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("POST /auth/token", authHandler(cfg.JWTSecret))

	stripAPI := func(h http.Handler) http.Handler {
		return http.StripPrefix("/api", h)
	}

	mux.Handle("/api/tickets",  jwtMiddleware(cfg.JWTSecret, stripAPI(ticketProxy)))
	mux.Handle("/api/tickets/", jwtMiddleware(cfg.JWTSecret, stripAPI(ticketProxy)))
	mux.Handle("/api/scan",     jwtMiddleware(cfg.JWTSecret, requireRole("scanner", stripAPI(ticketProxy))))
	mux.Handle("/api/events/",  jwtMiddleware(cfg.JWTSecret, stripAPI(ticketProxy)))
	mux.Handle("/admin/",       adminProxy)
	mux.Handle("/static/",      adminProxy)

	log.Printf("INFO api-gateway listening on :%s", cfg.Port)
	log.Printf("INFO → ticket-svc: %s", cfg.TicketSvcURL)
	log.Printf("INFO → admin:      %s", cfg.AdminSvcURL)

	if err := http.ListenAndServe(":"+cfg.Port, corsMiddleware(mux)); err != nil {
		log.Fatalf("FATAL: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
