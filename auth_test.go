package main

import (
	"testing"
)

func TestSignUp_StoresUserWithEmail(t *testing.T) {
	store := NewStore()
	SignUp(store, "alice", "alice@test.com", Email)

	u := store.GetUser("alice")
	if u == nil {
		t.Fatal("expected user alice")
	}
	if u.Handle != "alice" || u.Contact != "alice@test.com" || u.ContactType != Email {
		t.Errorf("got handle=%q contact=%q type=%v", u.Handle, u.Contact, u.ContactType)
	}
}

func TestSignUp_StoresUserWithSMS(t *testing.T) {
	store := NewStore()
	SignUp(store, "bob", "+1-555-1234", SMS)

	u := store.GetUser("bob")
	if u == nil {
		t.Fatal("expected user bob")
	}
	if u.ContactType != SMS {
		t.Errorf("got ContactType %v", u.ContactType)
	}
}
