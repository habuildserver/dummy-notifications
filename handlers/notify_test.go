package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/habuildserver/dummy-notifications/handlers"
	"github.com/habuildserver/dummy-notifications/store"
)

func TestSend_success(t *testing.T) {
	store.Clear()
	body := bytes.NewBufferString(`{"user_id":"u1","message":"hello"}`)
	req := httptest.NewRequest(http.MethodPost, "/send", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handlers.Send(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["receipt_id"] == "" {
		t.Fatal("expected receipt_id in response")
	}
	if len(store.All()) != 1 {
		t.Fatalf("expected 1 entry in store, got %d", len(store.All()))
	}
}

func TestSend_missing_fields(t *testing.T) {
	store.Clear()
	body := bytes.NewBufferString(`{"user_id":"u1"}`)
	req := httptest.NewRequest(http.MethodPost, "/send", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handlers.Send(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestSend_invalid_body(t *testing.T) {
	store.Clear()
	body := bytes.NewBufferString(`not-json`)
	req := httptest.NewRequest(http.MethodPost, "/send", body)
	w := httptest.NewRecorder()

	handlers.Send(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}
