package seatclaim

import (
	"context"
	"testing"
)

func TestStoreReturnsIndependentTags(t *testing.T) {
	store := NewStore()
	seat := Seat{ID: "C-3", EventID: "event", Section: "C", Row: "3", Number: 3, State: SeatAvailable, Version: 1, Tags: []string{"front"}}
	if err := store.Put(context.Background(), seat); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Get(context.Background(), seat.ID)
	if err != nil {
		t.Fatal(err)
	}
	loaded.Tags[0] = "changed"
	again, err := store.Get(context.Background(), seat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Tags[0] != "front" {
		t.Fatalf("stored tags changed through caller: %v", again.Tags)
	}
}

// TestListReturnsIndependentTags guards against the layout-pollution bug:
// List backs the Layout (seat map) endpoint, and callers rewrite a seat's tag
// in place to highlight it. The returned slice must not share the Tags backing
// array with the internal record, otherwise that highlight leaks into the
// stored seat and every subsequent Get/List/Summary sees the modified tag.
func TestListReturnsIndependentTags(t *testing.T) {
	store := NewStore()
	seat := Seat{ID: "D-4", EventID: "event", Section: "D", Row: "4", Number: 4, State: SeatAvailable, Version: 1, Tags: []string{"official", "aisle"}}
	if err := store.Put(context.Background(), seat); err != nil {
		t.Fatal(err)
	}

	listed, err := store.List(context.Background(), seat.EventID)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 {
		t.Fatalf("expected 1 seat, got %d", len(listed))
	}

	// Caller rewrites the seat's tag for highlighting, then grows the slice.
	listed[0].Tags[0] = "highlighted"
	listed[0].Tags = append(listed[0].Tags, "extra")

	// The stored record must still hold its official tags.
	stored, err := store.Get(context.Background(), seat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.Tags) != 2 || stored.Tags[0] != "official" || stored.Tags[1] != "aisle" {
		t.Fatalf("stored tags polluted through List caller: %v", stored.Tags)
	}

	// A fresh List must also reflect the pristine stored tags, not the caller edit.
	relaid, err := store.List(context.Background(), seat.EventID)
	if err != nil {
		t.Fatal(err)
	}
	if len(relaid) != 1 || len(relaid[0].Tags) != 2 || relaid[0].Tags[0] != "official" || relaid[0].Tags[1] != "aisle" {
		t.Fatalf("relaid tags polluted through List caller: %v", relaid[0].Tags)
	}
}
