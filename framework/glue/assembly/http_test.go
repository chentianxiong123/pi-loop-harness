package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"pi-loop-harness/framework/business/msgwall"
	"pi-loop-harness/framework/infra/data"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	db, err := data.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	mux := http.NewServeMux()
	registerRoutes(mux, db)
	return mux
}

func TestJSONAPIMessageRoundTrip(t *testing.T) {
	handler := testHandler(t)

	create := httptest.NewRequest(http.MethodPost, "/api/messages", strings.NewReader(`{"author":"张三","body":"你好"}`))
	create.Header.Set("Content-Type", "application/json")
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, create)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d: %s", created.Code, http.StatusCreated, created.Body.String())
	}

	var message msgwall.Message
	if err := json.Unmarshal(created.Body.Bytes(), &message); err != nil {
		t.Fatalf("decode created message: %v", err)
	}
	if message.ID == 0 || message.Author != "张三" || message.Body != "你好" || message.At.IsZero() {
		t.Fatalf("unexpected created message: %+v", message)
	}

	list := httptest.NewRequest(http.MethodGet, "/api/messages", nil)
	listed := httptest.NewRecorder()
	handler.ServeHTTP(listed, list)
	if listed.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d: %s", listed.Code, http.StatusOK, listed.Body.String())
	}
	var result struct {
		Messages []msgwall.Message `json:"messages"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode message list: %v", err)
	}
	if len(result.Messages) != 1 || result.Messages[0].ID != message.ID {
		t.Fatalf("unexpected messages: %+v", result.Messages)
	}
	if !result.Messages[0].At.Equal(message.At) {
		t.Fatalf("created time = %s, listed time = %s", message.At, result.Messages[0].At)
	}
}

func TestJSONAPIMessageValidation(t *testing.T) {
	handler := testHandler(t)
	request := httptest.NewRequest(http.MethodPost, "/api/messages", strings.NewReader(`{"author":"  ","body":"hello"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"error"`) {
		t.Fatalf("expected JSON error response, got %s", response.Body.String())
	}
}

func TestJSONAPIGreetingCounter(t *testing.T) {
	handler := testHandler(t)
	request := httptest.NewRequest(http.MethodPost, "/api/greet", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	var greeting greetingResponse
	if err := json.Unmarshal(response.Body.Bytes(), &greeting); err != nil {
		t.Fatalf("decode greeting: %v", err)
	}
	if greeting.Count != 1 || greeting.Message != "第 1 次循环" {
		t.Fatalf("unexpected greeting: %+v", greeting)
	}
}

func TestFrontendFallback(t *testing.T) {
	handler := testHandler(t)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if !strings.Contains(response.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("content type = %q, want HTML", response.Header().Get("Content-Type"))
	}
	if !strings.Contains(response.Body.String(), "<!doctype html>") {
		t.Fatalf("expected React HTML shell, got %s", response.Body.String())
	}
}
