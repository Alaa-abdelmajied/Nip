package main

import (
	"testing"
	"time"
)

func TestAddUser_StoresUser(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "alice@test.com", Email)

	u := store.GetUser("alice")
	if u == nil {
		t.Fatal("expected user alice")
	}
	if u.Handle != "alice" || u.Contact != "alice@test.com" || u.ContactType != Email {
		t.Errorf("user: got handle=%q contact=%q type=%v", u.Handle, u.Contact, u.ContactType)
	}
}

func TestAddUser_Duplicate_DoesNotOverwrite(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "alice@test.com", Email)
	store.AddUser("alice", "other@test.com", SMS)

	u := store.GetUser("alice")
	if u.Contact != "alice@test.com" || u.ContactType != Email {
		t.Errorf("duplicate should not overwrite: got contact=%q type=%v", u.Contact, u.ContactType)
	}
}

func TestAddFollow_and_Followees(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "a@a.com", Email)
	store.AddUser("bob", "b@b.com", Email)
	store.AddUser("carol", "c@c.com", Email)

	store.AddFollow("alice", "bob")
	store.AddFollow("alice", "carol")

	f := store.Followees("alice")
	if f == nil || !f["bob"] || !f["carol"] || len(f) != 2 {
		t.Errorf("Followees(alice): got %v", f)
	}
	if store.Followees("bob") != nil {
		t.Errorf("bob should have no followees")
	}
}

func TestAddPost_AssignsID_and_AllPosts(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "a@a.com", Email)

	p1 := &Post{Author: "alice", Body: "first", CreatedAt: time.Now()}
	p2 := &Post{Author: "alice", Body: "second", CreatedAt: time.Now()}
	store.AddPost(p1)
	store.AddPost(p2)

	if p1.ID != 1 || p2.ID != 2 {
		t.Errorf("IDs: got %d, %d", p1.ID, p2.ID)
	}
	posts := store.AllPosts()
	if len(posts) != 2 || posts[0].Body != "first" || posts[1].Body != "second" {
		t.Errorf("AllPosts: got %v", posts)
	}
}

func TestAllHandles_ReturnsAllUsers(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "a@a.com", Email)
	store.AddUser("bob", "b@b.com", Email)

	h := store.AllHandles()
	if len(h) != 2 {
		t.Errorf("AllHandles: got len %d, %v", len(h), h)
	}
	seen := map[string]bool{}
	for _, s := range h {
		seen[s] = true
	}
	if !seen["alice"] || !seen["bob"] {
		t.Errorf("AllHandles missing alice or bob: %v", h)
	}
}
