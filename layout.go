package seatclaim

type SectionSummary struct {
	Section   string
	Available int
	Held      int
	Claimed   int
}

func SummarizeLayout(seats []Seat) []SectionSummary {
	index := make(map[string]int)
	out := make([]SectionSummary, 0)
	for _, seat := range seats {
		position, exists := index[seat.Section]
		if !exists {
			position = len(out)
			index[seat.Section] = position
			out = append(out, SectionSummary{Section: seat.Section})
		}
		switch seat.State {
		case SeatAvailable:
			out[position].Available++
		case SeatHeld:
			out[position].Held++
		case SeatClaimed:
			out[position].Claimed++
		}
	}
	return out
}
