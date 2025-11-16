package router

import (
	"log"
	"net/http"
	"strings"
)

func getHashHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}

	hash := strings.TrimPrefix(r.URL.Path, "/")
	if idx := strings.Index(hash, "?"); idx != -1 {
		hash = hash[:idx]
	}

	if hash == "" {
		http.NotFound(w, r)
		return
	}

	if len(hash) > 10 {
		http.Error(w, "Invalid hash", http.StatusBadRequest)
		return
	}

	log.Printf("GET /%s\n", hash)
}

func postRegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	log.Println("POST /api/register")
}

func postLoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	log.Println("POST /api/login")
}

func getHealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	log.Println("GET /api/health")
}

func postShortenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	log.Println("POST /api/shorten")
}

func getAnalyticsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	hash := strings.TrimPrefix(r.URL.Path, "/api/analytics/")
	if idx := strings.Index(hash, "?"); idx != -1 {
		hash = hash[:idx]
	}

	if hash == "" || len(hash) > 10 {
		http.Error(w, "Invalid hash", http.StatusBadRequest)
		return
	}

	log.Printf("GET /api/analytics/%s\n", hash)
}

// getLinksHandler handles GET /api/links
func getLinksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// TODO: Implement get user links logic
	log.Println("GET /api/links")
}

// deleteHashHandler handles DELETE /api/links/{hash}
func deleteHashHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract hash from path: /api/links/{hash}
	hash := strings.TrimPrefix(r.URL.Path, "/api/links/")
	// Remove query parameters if any
	if idx := strings.Index(hash, "?"); idx != -1 {
		hash = hash[:idx]
	}

	// Validate hash format
	if hash == "" || len(hash) > 10 {
		http.Error(w, "Invalid hash", http.StatusBadRequest)
		return
	}

	log.Printf("DELETE /api/links/%s\n", hash)
}

func Router() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/register", postRegisterHandler)
	mux.HandleFunc("/api/login", postLoginHandler)
	mux.HandleFunc("/api/health", getHealthHandler)
	mux.HandleFunc("/api/shorten", postShortenHandler)
	mux.HandleFunc("/api/links", getLinksHandler)
	mux.HandleFunc("/api/analytics/", getAnalyticsHandler)
	mux.HandleFunc("/api/links/", deleteHashHandler)
	mux.HandleFunc("/", getHashHandler)

	return mux
}
