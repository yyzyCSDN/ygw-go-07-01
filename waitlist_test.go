package seatclaim

import (
	"reflect"
	"testing"
)

// TestWaitlistZeroValueFirstJoinDoesNotPanic reproduces the original bug: a
// Waitlist used directly as a struct field without NewWaitlist has a nil
// entries map, so the first user joining any section panicked with
// "assignment to entry in nil map". The first join must now succeed.
func TestWaitlistZeroValueFirstJoinDoesNotPanic(t *testing.T) {
	var w Waitlist

	if ok := w.Join("A", "user-1"); !ok {
		t.Fatalf("first join into zero-value waitlist returned false, want true")
	}
	if members := w.Members("A"); len(members) != 1 || members[0] != "user-1" {
		t.Fatalf("unexpected members after first join: %v", members)
	}
}

// TestWaitlistZeroValueMatchesExplicit ensures a zero-value queue (newly
// created) behaves identically to one built with NewWaitlist across join,
// duplicate prevention, pop, and membership.
func TestWaitlistZeroValueMatchesExplicit(t *testing.T) {
	var zero Waitlist
	explicit := NewWaitlist()

	for _, w := range []*Waitlist{&zero, explicit} {
		if ok := w.Join("A", "user-1"); !ok {
			t.Fatalf("first join returned false, want true")
		}
		if ok := w.Join("A", "user-2"); !ok {
			t.Fatalf("second join returned false, want true")
		}
		// Same user joining the same section again must be rejected.
		if ok := w.Join("A", "user-1"); ok {
			t.Fatalf("duplicate join returned true, want false")
		}
		// The same user may still join a different section.
		if ok := w.Join("B", "user-1"); !ok {
			t.Fatalf("join into a different section returned false, want true")
		}
	}

	if got, want := zero.Members("A"), explicit.Members("A"); !reflect.DeepEqual(got, want) {
		t.Fatalf("zero-value vs explicit members differ: %v vs %v", got, want)
	}

	// Pop drains the queue in join order for each queue type.
	for _, w := range []*Waitlist{&zero, explicit} {
		if user, ok := w.Pop("A"); !ok || user != "user-1" {
			t.Fatalf("first pop = (%q, %v), want (user-1, true)", user, ok)
		}
		if user, ok := w.Pop("A"); !ok || user != "user-2" {
			t.Fatalf("second pop = (%q, %v), want (user-2, true)", user, ok)
		}
		if _, ok := w.Pop("A"); ok {
			t.Fatalf("pop on drained section returned true, want false")
		}
	}
}

// TestWaitlistZeroValuePopAndMembersAreSafe exercises the read paths on a
// freshly created (zero-value) queue before any join has occurred.
func TestWaitlistZeroValuePopAndMembersAreSafe(t *testing.T) {
	var w Waitlist

	if user, ok := w.Pop("A"); ok || user != "" {
		t.Fatalf("pop on empty zero-value queue = (%q, %v), want (\"\", false)", user, ok)
	}
	if members := w.Members("A"); members != nil && len(members) != 0 {
		t.Fatalf("members on empty zero-value queue = %v, want empty", members)
	}
}
