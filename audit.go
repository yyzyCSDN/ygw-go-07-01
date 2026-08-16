package seatclaim

import (
	"sync"
	"time"
)

type AuditEvent struct {
	SeatID string
	UserID string
	Action string
	At     time.Time
}

type AuditLog struct {
	mu     sync.Mutex
	events []AuditEvent
}

func (l *AuditLog) Add(event AuditEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, event)
}

func (l *AuditLog) ForSeat(seatID string) []AuditEvent {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]AuditEvent, 0)
	for _, event := range l.events {
		if event.SeatID == seatID {
			out = append(out, event)
		}
	}
	return out
}
