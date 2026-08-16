package seatclaim

import "strings"

func ValidateSeat(seat Seat) error {
	if strings.TrimSpace(seat.ID) == "" || strings.TrimSpace(seat.EventID) == "" || strings.TrimSpace(seat.Section) == "" || strings.TrimSpace(seat.Row) == "" || seat.Number < 1 || seat.Version < 1 {
		return ErrInvalidSeat
	}
	switch seat.State {
	case SeatAvailable:
		if seat.Holder != "" || seat.HoldToken != "" || !seat.HoldUntil.IsZero() || seat.ClaimedBy != "" {
			return ErrInvalidSeat
		}
	case SeatHeld:
		if seat.Holder == "" || seat.HoldToken == "" || seat.HoldUntil.IsZero() || seat.ClaimedBy != "" {
			return ErrInvalidSeat
		}
	case SeatClaimed:
		if seat.ClaimedBy == "" || seat.Holder != "" || seat.HoldToken != "" || !seat.HoldUntil.IsZero() {
			return ErrInvalidSeat
		}
	default:
		return ErrInvalidSeat
	}
	return nil
}
