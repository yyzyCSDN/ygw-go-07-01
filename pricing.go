package seatclaim

import "sync"

type Quote struct {
	SeatID    string
	Currency  string
	BaseCents int64
	FeeCents  int64
}

func (q Quote) TotalCents() int64 { return q.BaseCents + q.FeeCents }

type PriceBook struct {
	mu       sync.RWMutex
	sections map[string]int64
	feeBPS   int64
}

func NewPriceBook(feeBPS int64) *PriceBook {
	return &PriceBook{sections: make(map[string]int64), feeBPS: feeBPS}
}

func (b *PriceBook) Set(section string, cents int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sections[section] = cents
}

func (b *PriceBook) Quote(event Event, seat Seat) (Quote, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	base, exists := b.sections[seat.Section]
	if !exists {
		return Quote{}, ErrPriceMissing
	}
	return Quote{SeatID: seat.ID, Currency: event.Currency, BaseCents: base, FeeCents: base * b.feeBPS / 10000}, nil
}
