package seatclaim

import (
	"errors"
	"strings"
	"testing"
)

func TestDecodeSeatsPreservesValidationCause(t *testing.T) {
	data := []byte(`[{"id":"","event_id":"event","section":"A","row":"1","number":1,"state":"available","version":1}]`)

	_, err := DecodeSeats(data)
	if err == nil {
		t.Fatal("DecodeSeats() error = nil, want invalid seat error")
	}
	if !errors.Is(err, ErrInvalidSeat) {
		t.Fatalf("DecodeSeats() error = %v, want ErrInvalidSeat in error chain", err)
	}
	if !strings.Contains(err.Error(), "invalid seat in snapshot") {
		t.Fatalf("DecodeSeats() error = %q, want snapshot context", err)
	}
}
