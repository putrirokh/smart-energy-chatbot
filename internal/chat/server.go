package chat

import (
	"encoding/json"
	"net/http"
	"strings"

	"smartenergy/internal/ai"
	"smartenergy/internal/web"
)

// Server serves the web chat UI and its JSON API.
type Server struct {
	asker ai.AskClient
	table map[string][]string
}

// NewServer creates a Server that answers questions about table.
func NewServer(asker ai.AskClient, table map[string][]string) *Server {
	return &Server{asker: asker, table: table}
}

// Handler returns the HTTP handler with all routes mounted.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("POST /api/chat", s.handleChat)
	// Register the wrong method explicitly: without this, GET /api/chat
	// would fall through to the static file handler below and return 404
	// instead of 405, because "/" matches every path.
	mux.HandleFunc("GET /api/chat", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed, use POST"})
	})
	mux.Handle("/", web.Handler())
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Question string `json:"question"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	question := strings.TrimSpace(req.Question)
	if question == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "question must not be empty"})
		return
	}

	answer, err := s.asker.Ask(s.table, question)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"answer": answer})
}

// writeJSON writes v as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
