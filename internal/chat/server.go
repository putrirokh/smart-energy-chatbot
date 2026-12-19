package chat

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"

	"smartenergy/internal/ai"
	"smartenergy/internal/energy"
	"smartenergy/internal/web"
)

// QA is one question-answer exchange.
type QA struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// maxHistory bounds how many exchanges the server keeps in memory.
const maxHistory = 50

// Server serves the web chat UI and its JSON API.
type Server struct {
	asker       ai.AskClient
	recommender ai.TipGenerator
	table       map[string][]string

	mu      sync.Mutex
	history []QA
}

// NewServer creates a Server that answers questions about table and
// produces recommendations via recommender.
func NewServer(asker ai.AskClient, recommender ai.TipGenerator, table map[string][]string) *Server {
	return &Server{asker: asker, recommender: recommender, table: table, history: []QA{}}
}

// Handler returns the HTTP handler with all routes mounted.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("POST /api/chat", s.handleChat)
	mux.HandleFunc("POST /api/recommend", s.handleRecommend)
	mux.HandleFunc("GET /api/history", s.handleHistory)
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

	s.mu.Lock()
	s.history = append(s.history, QA{Question: question, Answer: answer})
	if len(s.history) > maxHistory {
		s.history = s.history[len(s.history)-maxHistory:]
	}
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]string{"answer": answer})
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.history)
}

func (s *Server) handleRecommend(w http.ResponseWriter, r *http.Request) {
	stats, err := energy.ComputeStats(s.table)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	tips, err := s.recommender.Generate(ai.BuildRecommendationPrompt(stats))
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"tips": tips})
}

// writeJSON writes v as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
