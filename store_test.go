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
