package seatclaim

import (
	"context"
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

// TestLayoutCallerTagEditDoesNotLeakIntoStore reproduces the layout-pollution
// bug: after the seat map (Layout) returns, the page rewrites a seat's tag in
// place to highlight it. That caller-side edit must not mutate the stored
// official record, so later lookups by seat number, quotes, and section
// summaries keep seeing the original tags.
func TestLayoutCallerTagEditDoesNotLeakIntoStore(t *testing.T) {
	now := time.Unix(300, 0)
	event := Event{ID: "gala", Name: "Gala", Currency: "CNY", StartsAt: now.Add(time.Hour)}
	service := NewService(event, 500, func() time.Time { return now })

	seat := Seat{ID: "E-5", EventID: event.ID, Section: "E", Row: "5", Number: 5, Tags: []string{"official", "aisle"}}
	if err := service.AddSeat(context.Background(), seat, 10000); err != nil {
		t.Fatal(err)
	}

	// Seat map endpoint returns the layout; the page rewrites a tag for highlight.
	layout, err := service.Layout(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(layout) != 1 {
		t.Fatalf("expected 1 seat in layout, got %d", len(layout))
	}
	layout[0].Tags[0] = "highlighted"
	layout[0].Tags = append(layout[0].Tags, "extra")

	// Lookup by seat number must still report the stored official tags.
	queried, err := service.Seat(context.Background(), seat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(queried.Tags) != 2 || queried.Tags[0] != "official" || queried.Tags[1] != "aisle" {
		t.Fatalf("query tags polluted by layout caller: %v", queried.Tags)
	}

	// Quote is keyed off the stored seat; its section must be unchanged.
	quote, err := service.Quote(context.Background(), seat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if quote.TotalCents() != 10500 {
		t.Fatalf("unexpected quote after layout caller edit: %+v", quote)
	}

	// Section statistics read the stored layout, not the caller-mutated slice.
	summary, err := service.Summary(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(summary) != 1 || summary[0].Section != "E" || summary[0].Available != 1 {
		t.Fatalf("unexpected summary after layout caller edit: %+v", summary)
	}

	// A fresh Layout must also show the official tags, not the highlight.
	relaid, err := service.Layout(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(relaid) != 1 || len(relaid[0].Tags) != 2 || relaid[0].Tags[0] != "official" || relaid[0].Tags[1] != "aisle" {
		t.Fatalf("relaid layout tags polluted by prior caller edit: %v", relaid[0].Tags)
	}
}
