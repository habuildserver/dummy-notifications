package store

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type Entry struct {
	ReceiptID string
	UserID    string
	Message   string
	CreatedAt time.Time
}

var (
	mu      sync.Mutex
	entries []Entry
)

func NewID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func Append(e Entry) {
	mu.Lock()
	defer mu.Unlock()
	entries = append(entries, e)
}

func All() []Entry {
	mu.Lock()
	defer mu.Unlock()
	out := make([]Entry, len(entries))
	copy(out, entries)
	return out
}

func Clear() {
	mu.Lock()
	defer mu.Unlock()
	entries = nil
}
