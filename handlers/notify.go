package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/habuildserver/dummy-notifications/store"
)

type sendRequest struct {
	UserID  string `json:"user_id"`
	Message string `json:"message"`
}

type sendResponse struct {
	ReceiptID string `json:"receipt_id"`
}

func Send(w http.ResponseWriter, r *http.Request) {
	var req sendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.UserID == "" || req.Message == "" {
		http.Error(w, "user_id and message are required", http.StatusBadRequest)
		return
	}

	entry := store.Entry{
		ReceiptID: store.NewID(),
		UserID:    req.UserID,
		Message:   req.Message,
		CreatedAt: time.Now().UTC(),
	}
	store.Append(entry)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sendResponse{ReceiptID: entry.ReceiptID})
}
