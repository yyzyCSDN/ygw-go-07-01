package seatclaim

import "errors"

var (
	ErrInvalidSeat     = errors.New("invalid event seat")
	ErrSeatNotFound    = errors.New("event seat not found")
	ErrSeatUnavailable = errors.New("event seat is unavailable")
	ErrInvalidHold     = errors.New("invalid event seat hold")
	ErrHoldExpired     = errors.New("event seat hold expired")
	ErrPriceMissing    = errors.New("event section price missing")
)
