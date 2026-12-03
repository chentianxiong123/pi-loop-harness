package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"pi-loop-harness/framework/business/hello"
	"pi-loop-harness/framework/business/msgwall"
	"pi-loop-harness/framework/glue/interfaces/infra"
	"pi-loop-harness/framework/infra/web"
)

const maxJSONBody = 1 << 20

// greetHandler exposes greeting and counter capabilities as a JSON API.
type greetHandler struct {
	s infra.Store
}

type greetingResponse struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	Count   int    `json:"count"`
}

func (h *greetHandler) greet(w http.ResponseWriter, r *http.Request) {
	count, err := h.s.Count(r.Context())
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "could not read greeting count")
		return
	}
	g := hello.Greet(hello.GreetInput{Name: "Hello, Framework", Count: count})
	writeJSON(w, http.StatusOK, greetingResponse{Title: g.Title, Message: g.Message, Count: count})
}

func (h *greetHandler) greetOnce(w http.ResponseWriter, r *http.Request) {
	count, err := h.s.Incr(r.Context())
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "could not update greeting count")
		return
	}
	g := hello.Greet(hello.GreetInput{Name: "Hello, Framework", Count: count})
	writeJSON(w, http.StatusOK, greetingResponse{Title: g.Title, Message: g.Message, Count: count})
}

func (h *greetHandler) count(w http.ResponseWriter, r *http.Request) {
	count, err := h.s.Count(r.Context())
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "could not read greeting count")
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Count int `json:"count"`
	}{Count: count})
}

// msgwallHandler exposes message list and creation endpoints as JSON.
type msgwallHandler struct {
	s infra.Store
}

type createMessageRequest struct {
	Author string `json:"author"`
	Body   string `json:"body"`
}

func (h *msgwallHandler) list(w http.ResponseWriter, r *http.Request) {
	messages, err := h.s.ListMessages(r.Context(), 50)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "could not load messages")
		return
	}
	if messages == nil {
		messages = []msgwall.Message{}
	}
	writeJSON(w, http.StatusOK, struct {
		Messages []msgwall.Message `json:"messages"`
	}{Messages: messages})
}

func (h *msgwallHandler) create(w http.ResponseWriter, r *http.Request) {
	var input createMessageRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}
	message, err := msgwall.New(input.Author, input.Body, time.Now())
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.s.CreateMessage(r.Context(), message.Author, message.Body)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "could not save message")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(value); err != nil {
		log.Printf("encode JSON response: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(body.Bytes())
}

func writeAPIError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, struct {
		Error string `json:"error"`
	}{Error: message})
}

func apiNotFound(w http.ResponseWriter, r *http.Request) {
	writeAPIError(w, http.StatusNotFound, "API endpoint not found")
}

// registerRoutes connects business capabilities, the JSON API, and the React app.
func registerRoutes(mux *http.ServeMux, db *sql.DB) {
	store := &processor{db: db}
	greetings := &greetHandler{s: store}
	messages := &msgwallHandler{s: store}

	mux.HandleFunc("GET /api/greet", greetings.greet)
	mux.HandleFunc("POST /api/greet", greetings.greetOnce)
	mux.HandleFunc("GET /api/count", greetings.count)
	mux.HandleFunc("GET /api/messages", messages.list)
	mux.HandleFunc("POST /api/messages", messages.create)
	mux.HandleFunc("/api", apiNotFound)
	mux.HandleFunc("/api/", apiNotFound)
	mux.Handle("/", web.Handler())
}
