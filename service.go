package seatclaim

import (
	"context"
	"time"
)

type Service struct {
	event    Event
	store    *Store
	holder   *Holder
	prices   *PriceBook
	waitlist *Waitlist
	audit    *AuditLog
	now      func() time.Time
}

func NewService(event Event, feeBPS int64, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	store := NewStore()
	return &Service{event: event, store: store, holder: NewHolder(store, now), prices: NewPriceBook(feeBPS), waitlist: NewWaitlist(), audit: &AuditLog{}, now: now}
}

func (s *Service) AddSeat(ctx context.Context, seat Seat, priceCents int64) error {
	if seat.State == "" {
		seat.State = SeatAvailable
	}
	if seat.Version == 0 {
		seat.Version = 1
	}
	if err := s.store.Put(ctx, seat); err != nil {
		return err
	}
	s.prices.Set(seat.Section, priceCents)
	return nil
}

func (s *Service) Hold(ctx context.Context, seatID, userID string, ttl time.Duration) (Hold, error) {
	hold, err := s.holder.Create(ctx, seatID, userID, ttl)
	if err == nil {
		s.audit.Add(AuditEvent{SeatID: seatID, UserID: userID, Action: "hold", At: s.now()})
	}
	return hold, err
}

func (s *Service) Confirm(ctx context.Context, hold Hold) (Seat, error) {
	seat, err := s.holder.Confirm(ctx, hold)
	if err == nil {
		s.audit.Add(AuditEvent{SeatID: hold.SeatID, UserID: hold.UserID, Action: "claim", At: s.now()})
	}
	return seat, err
}

func (s *Service) Release(ctx context.Context, hold Hold) error {
	defer s.audit.Add(AuditEvent{SeatID: hold.SeatID, UserID: hold.UserID, Action: "release", At: s.now()})
	if err := s.holder.Release(ctx, hold); err != nil {
		return err
	}
	return nil
}

func (s *Service) SweepExpired(ctx context.Context) ([]string, error) {
	seats, err := s.store.List(ctx, s.event.ID)
	if err != nil {
		return nil, err
	}
	released := make([]string, 0)
	for _, seat := range seats {
		if seat.State == SeatHeld && !seat.HoldUntil.After(s.now()) {
			hold := Hold{SeatID: seat.ID, UserID: seat.Holder, Token: seat.HoldToken, Expires: seat.HoldUntil}
			if err := s.holder.Release(ctx, hold); err != nil {
				return released, err
			}
			released = append(released, seat.ID)
		}
	}
	return released, nil
}

func (s *Service) Seat(ctx context.Context, id string) (Seat, error) { return s.store.Get(ctx, id) }

func (s *Service) Quote(ctx context.Context, id string) (Quote, error) {
	seat, err := s.store.Get(ctx, id)
	if err != nil {
		return Quote{}, err
	}
	return s.prices.Quote(s.event, seat)
}

func (s *Service) Layout(ctx context.Context) ([]Seat, error) { return s.store.List(ctx, s.event.ID) }

func (s *Service) JoinWaitlist(section, userID string) bool { return s.waitlist.Join(section, userID) }

func (s *Service) NextWaitlisted(section string) (string, bool) { return s.waitlist.Pop(section) }

func (s *Service) Audit(seatID string) []AuditEvent { return s.audit.ForSeat(seatID) }

func (s *Service) Summary(ctx context.Context) ([]SectionSummary, error) {
	seats, err := s.Layout(ctx)
	if err != nil {
		return nil, err
	}
	return SummarizeLayout(seats), nil
}
