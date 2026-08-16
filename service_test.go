package seatclaim

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestHoldConfirmAndQuote(t *testing.T) {
	now := time.Unix(100, 0)
	event := Event{ID: "concert", Name: "Concert", Currency: "CNY", StartsAt: now.Add(time.Hour)}
	service := NewService(event, 500, func() time.Time { return now })
	seat := Seat{ID: "A-1", EventID: event.ID, Section: "A", Row: "1", Number: 1, Tags: []string{"aisle"}}
	if err := service.AddSeat(context.Background(), seat, 10000); err != nil {
		t.Fatal(err)
	}
	hold, err := service.Hold(context.Background(), seat.ID, "user-1", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := service.Confirm(context.Background(), hold)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.State != SeatClaimed || claimed.ClaimedBy != "user-1" {
		t.Fatalf("unexpected claim: %+v", claimed)
	}
	quote, err := service.Quote(context.Background(), seat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if quote.TotalCents() != 10500 {
		t.Fatalf("unexpected quote: %+v", quote)
	}
}

func TestExpiredHoldReturnsSeatToLayout(t *testing.T) {
	now := time.Unix(200, 0)
	event := Event{ID: "play", StartsAt: now.Add(time.Hour)}
	service := NewService(event, 0, func() time.Time { return now })
	seat := Seat{ID: "B-2", EventID: event.ID, Section: "B", Row: "2", Number: 2}
	if err := service.AddSeat(context.Background(), seat, 5000); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Hold(context.Background(), seat.ID, "user-2", time.Second); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Second)
	if released, err := service.SweepExpired(context.Background()); err != nil || len(released) != 1 {
		t.Fatalf("unexpected sweep: released=%v err=%v", released, err)
	}
	current, err := service.Seat(context.Background(), seat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.State != SeatAvailable {
		t.Fatalf("seat was not released: %+v", current)
	}
}

func TestRejectedReleaseDoesNotWriteAuditEvent(t *testing.T) {
	now := time.Unix(300, 0)
	event := Event{ID: "show", StartsAt: now.Add(time.Hour)}
	service := NewService(event, 0, func() time.Time { return now })
	seat := Seat{ID: "A-5", EventID: event.ID, Section: "A", Row: "1", Number: 5}
	if err := service.AddSeat(context.Background(), seat, 1000); err != nil {
		t.Fatal(err)
	}
	hold, err := service.Hold(context.Background(), seat.ID, "user", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	hold.Token = "wrong"
	if err := service.Release(context.Background(), hold); !errors.Is(err, ErrInvalidHold) {
		t.Fatalf("expected invalid hold, got %v", err)
	}
	events := service.Audit(seat.ID)
	if len(events) != 1 || events[0].Action != "hold" {
		t.Fatalf("rejected release changed audit history: %+v", events)
	}
}
