package seatclaim

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

type Holder struct {
	store  *Store
	now    func() time.Time
	serial atomic.Uint64
}

func NewHolder(store *Store, now func() time.Time) *Holder {
	if now == nil {
		now = time.Now
	}
	return &Holder{store: store, now: now}
}

func (h *Holder) Create(ctx context.Context, seatID, userID string, ttl time.Duration) (Hold, error) {
	if userID == "" || ttl <= 0 {
		return Hold{}, ErrInvalidHold
	}
	token := fmt.Sprintf("hold-%d", h.serial.Add(1))
	expires := h.now().Add(ttl)
	seat, err := h.store.Update(ctx, seatID, func(seat Seat) (Seat, error) {
		if seat.State != SeatAvailable {
			return Seat{}, ErrSeatUnavailable
		}
		seat.State = SeatHeld
		seat.Holder = userID
		seat.HoldToken = token
		seat.HoldUntil = expires
		return seat, nil
	})
	if err != nil {
		return Hold{}, err
	}
	return Hold{SeatID: seat.ID, UserID: userID, Token: token, Expires: expires}, nil
}

func (h *Holder) Confirm(ctx context.Context, hold Hold) (Seat, error) {
	return h.store.Update(ctx, hold.SeatID, func(seat Seat) (Seat, error) {
		if seat.State != SeatHeld || seat.Holder != hold.UserID || seat.HoldToken != hold.Token {
			return Seat{}, ErrInvalidHold
		}
		if !seat.HoldUntil.After(h.now()) {
			return Seat{}, ErrHoldExpired
		}
		seat.State = SeatClaimed
		seat.ClaimedBy = hold.UserID
		seat.Holder = ""
		seat.HoldToken = ""
		seat.HoldUntil = time.Time{}
		return seat, nil
	})
}

func (h *Holder) Release(ctx context.Context, hold Hold) error {
	_, err := h.store.Update(ctx, hold.SeatID, func(seat Seat) (Seat, error) {
		if seat.State != SeatHeld || seat.Holder != hold.UserID || seat.HoldToken != hold.Token {
			return Seat{}, ErrInvalidHold
		}
		seat.State = SeatAvailable
		seat.Holder = ""
		seat.HoldToken = ""
		seat.HoldUntil = time.Time{}
		return seat, nil
	})
	return err
}
