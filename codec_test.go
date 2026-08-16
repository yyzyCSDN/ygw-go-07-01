package seatclaim

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// TestDecodeSeatsWrapsInvalidSeatCause guards the import error propagation.
// A snapshot whose JSON is well-formed but that carries an empty seat id is
// rejected by ValidateSeat with ErrInvalidSeat. DecodeSeats must keep the
// snapshot framing in the message while still wrapping ErrInvalidSeat so that
// callers can classify the failure with errors.Is.
func TestDecodeSeatsWrapsInvalidSeatCause(t *testing.T) {
	snapshot := []byte(`[
		{"id": "", "event_id": "concert", "section": "A", "row": "1", "number": 1, "state": "available", "version": 1}
	]`)
	seats, err := DecodeSeats(snapshot)
	if err == nil {
		t.Fatalf("expected error decoding snapshot with empty seat id, got seats=%v", seats)
	}
	if !errors.Is(err, ErrInvalidSeat) {
		t.Fatalf("expected error to wrap ErrInvalidSeat so it is classifiable, got: %v", err)
	}
	if !strings.Contains(err.Error(), "snapshot") {
		t.Fatalf("expected snapshot context in error message, got: %v", err)
	}
}

// TestDecodeSeatsRoundTripValidSnapshot ensures the happy path still decodes a
// well-formed snapshot after the wrapping change.
func TestDecodeSeatsRoundTripValidSnapshot(t *testing.T) {
	seats := []Seat{
		{ID: "A-1", EventID: "concert", Section: "A", Row: "1", Number: 1, State: SeatAvailable, Version: 1},
		{ID: "B-2", EventID: "concert", Section: "B", Row: "2", Number: 2, State: SeatAvailable, Version: 1},
	}
	data, err := EncodeSeats(seats)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeSeats(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(decoded) != len(seats) {
		t.Fatalf("expected %d seats, got %d", len(seats), len(decoded))
	}
}

// TestDecodeSeatsWrapsMalformedJSON confirms the JSON decode path also keeps
// its cause wrapped and classifiable.
func TestDecodeSeatsWrapsMalformedJSON(t *testing.T) {
	_, err := DecodeSeats([]byte(`[{`))
	if err == nil {
		t.Fatal("expected error decoding malformed snapshot, got nil")
	}
	if !strings.Contains(err.Error(), "snapshot") {
		t.Fatalf("expected snapshot context in error message, got: %v", err)
	}
	var syntaxError *json.SyntaxError
	if !errors.As(err, &syntaxError) {
		t.Fatalf("expected wrapped json decode error to be classifiable, got: %v", err)
	}
}
