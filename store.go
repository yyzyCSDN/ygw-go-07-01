package seatclaim

import (
	"context"
	"sort"
	"sync"
)

type Store struct {
	mu    sync.RWMutex
	seats map[string]Seat
}

func NewStore() *Store { return &Store{seats: make(map[string]Seat)} }

func (s *Store) Put(ctx context.Context, seat Seat) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ValidateSeat(seat); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seats[seat.ID] = seat.Clone()
	return nil
}

func (s *Store) Get(ctx context.Context, id string) (Seat, error) {
	if err := ctx.Err(); err != nil {
		return Seat{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	seat, exists := s.seats[id]
	if !exists {
		return Seat{}, ErrSeatNotFound
	}
	return seat.Clone(), nil
}

func (s *Store) Update(ctx context.Context, id string, change func(Seat) (Seat, error)) (Seat, error) {
	if err := ctx.Err(); err != nil {
		return Seat{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.seats[id]
	if !exists {
		return Seat{}, ErrSeatNotFound
	}
	next, err := change(current.Clone())
	if err != nil {
		return Seat{}, err
	}
	if err := ValidateSeat(next); err != nil {
		return Seat{}, err
	}
	next.Version = current.Version + 1
	s.seats[id] = next.Clone()
	return next.Clone(), nil
}

func (s *Store) List(ctx context.Context, eventID string) ([]Seat, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	seats := make([]Seat, 0)
	for _, seat := range s.seats {
		if seat.EventID == eventID {
			seats = append(seats, seat.Clone())
		}
	}
	sort.Slice(seats, func(i, j int) bool {
		if seats[i].Section != seats[j].Section {
			return seats[i].Section < seats[j].Section
		}
		if seats[i].Row != seats[j].Row {
			return seats[i].Row < seats[j].Row
		}
		return seats[i].Number < seats[j].Number
	})
	return seats, nil
}
