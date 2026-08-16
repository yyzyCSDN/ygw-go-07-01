package seatclaim

import "time"

type SeatState string

const (
	SeatAvailable SeatState = "available"
	SeatHeld      SeatState = "held"
	SeatClaimed   SeatState = "claimed"
)

type Seat struct {
	ID        string    `json:"id"`
	EventID   string    `json:"event_id"`
	Section   string    `json:"section"`
	Row       string    `json:"row"`
	Number    int       `json:"number"`
	State     SeatState `json:"state"`
	Holder    string    `json:"holder,omitempty"`
	HoldToken string    `json:"hold_token,omitempty"`
	HoldUntil time.Time `json:"hold_until,omitempty"`
	ClaimedBy string    `json:"claimed_by,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	Version   int64     `json:"version"`
}

func (s Seat) Clone() Seat {
	s.Tags = append([]string(nil), s.Tags...)
	return s
}

type Hold struct {
	SeatID  string
	UserID  string
	Token   string
	Expires time.Time
}
