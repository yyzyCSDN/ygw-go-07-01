package main

import (
	"context"
	"fmt"
	"time"

	"example.com/ygw-go-07-01"
)

func main() {
	now := time.Now()
	event := seatclaim.Event{ID: "demo-event", Name: "Demo", Currency: "CNY", StartsAt: now.Add(time.Hour)}
	service := seatclaim.NewService(event, 500, time.Now)
	seat := seatclaim.Seat{ID: "A-1", EventID: event.ID, Section: "A", Row: "1", Number: 1}
	if err := service.AddSeat(context.Background(), seat, 10000); err != nil {
		panic(err)
	}
	hold, err := service.Hold(context.Background(), seat.ID, "demo-user", time.Minute)
	if err != nil {
		panic(err)
	}
	claimed, err := service.Confirm(context.Background(), hold)
	if err != nil {
		panic(err)
	}
	fmt.Printf("seat %s is %s by %s\n", claimed.ID, claimed.State, claimed.ClaimedBy)
}
