package httpadapter

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"southpark-messenger-api/app"
	"southpark-messenger-api/domain"
)

type Handler struct {
	service app.SendMessageService
}

func NewHandler(service app.SendMessageService) http.Handler {
	h := Handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /messages", h.sendMessage)
	return h.withLogging(mux)
}

type messageRequest struct {
	Author string `json:"author"`
	Body   string `json:"body"`
}

func (h Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h Handler) sendMessage(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request messageRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON request body"})
		return
	}
	message, err := h.service.Send(r.Context(), request.Author, request.Body)
	if errors.Is(err, domain.ErrInvalidMessage) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		log.Printf("publish message: %v", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "message service is temporarily unavailable"})
		return
	}
	writeJSON(w, http.StatusAccepted, message)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (h Handler) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		log.Printf("%s %s", r.Method, r.URL.Path)
	})
}
