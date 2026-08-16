package seatclaim

import "sync"

type Waitlist struct {
	mu      sync.Mutex
	entries map[string][]string
}

func NewWaitlist() *Waitlist { return &Waitlist{entries: make(map[string][]string)} }

func (w *Waitlist) Join(section, userID string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	// A zero-value Waitlist (used directly as a struct field without
	// NewWaitlist) has a nil entries map; lazily initialize it so the first
	// join behaves identically to an explicitly created queue.
	if w.entries == nil {
		w.entries = make(map[string][]string)
	}
	for _, current := range w.entries[section] {
		if current == userID {
			return false
		}
	}
	w.entries[section] = append(w.entries[section], userID)
	return true
}

func (w *Waitlist) Pop(section string) (string, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	users := w.entries[section]
	if len(users) == 0 {
		return "", false
	}
	user := users[0]
	w.entries[section] = append([]string(nil), users[1:]...)
	return user, true
}

func (w *Waitlist) Members(section string) []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]string(nil), w.entries[section]...)
}
