package seatclaim

import "testing"

func TestZeroValueWaitlistAcceptsFirstMember(t *testing.T) {
	var waitlist Waitlist

	if !waitlist.Join("A", "user-1") {
		t.Fatal("first waitlist member was rejected")
	}
	if waitlist.Join("A", "user-1") {
		t.Fatal("duplicate waitlist member was accepted")
	}

	members := waitlist.Members("A")
	if len(members) != 1 || members[0] != "user-1" {
		t.Fatalf("unexpected members: %v", members)
	}
}
