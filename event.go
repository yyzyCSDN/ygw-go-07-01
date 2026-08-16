package seatclaim

import "time"

type Event struct {
	ID       string
	Name     string
	Currency string
	StartsAt time.Time
}

func (e Event) OpenForClaims(now time.Time) bool {
	return e.ID != "" && e.StartsAt.After(now)
}
