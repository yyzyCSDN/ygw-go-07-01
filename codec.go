package seatclaim

import (
	"encoding/json"
	"fmt"
)

func EncodeSeats(seats []Seat) ([]byte, error) {
	data, err := json.MarshalIndent(seats, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode seat snapshot: %w", err)
	}
	return data, nil
}

func DecodeSeats(data []byte) ([]Seat, error) {
	var seats []Seat
	if err := json.Unmarshal(data, &seats); err != nil {
		return nil, fmt.Errorf("decode seat snapshot: %w", err)
	}
	for i, seat := range seats {
		if err := ValidateSeat(seat); err != nil {
			return nil, fmt.Errorf("invalid seat in snapshot at index %d: %w", i, err)
		}
	}
	return seats, nil
}
