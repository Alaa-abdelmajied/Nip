package main

import (
	"testing"
	"time"
)

func at(h, m, s int) time.Time {
	return time.Date(2025, 1, 1, h, m, s, 0, time.UTC)
}

func addPost(store *Store, author, body string, hasNipNip bool, mentioned []string, created time.Time) {
	p := &Post{
		Author:    author,
		Body:      body,
		CreatedAt: created,
		HasNipNip: hasNipNip,
		Mentioned: mentioned,
	}
	store.AddPost(p)
}

func TestGetTimeline_Order_MentionsThenFollowThenNipNip(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "a@a.com", Email)
	store.AddUser("bob", "b@b.com", Email)
	store.AddUser("carol", "c@c.com", Email)
	store.AddFollow("alice", "bob")

	addPost(store, "bob", "bob post", false, nil, at(12, 0, 1))
	addPost(store, "carol", "hey @alice", false, []string{"alice"}, at(12, 0, 2))
	addPost(store, "bob", "hi @alice", false, []string{"alice"}, at(12, 0, 3))
	addPost(store, "carol", "#NipNip global", true, nil, at(12, 0, 4))

	tl := GetTimeline(store, "alice")
	if len(tl) != 4 {
		t.Fatalf("expected 4 posts, got %d", len(tl))
	}
	if tl[0].Body != "hi @alice" || tl[0].Author != "bob" {
		t.Errorf("first should be mention from bob: got %s @%s", tl[0].Body, tl[0].Author)
	}
	if tl[1].Body != "hey @alice" || tl[1].Author != "carol" {
		t.Errorf("second should be mention from carol: got %s @%s", tl[1].Body, tl[1].Author)
	}
	if tl[2].Body != "bob post" {
		t.Errorf("third should be followee post: got %s", tl[2].Body)
	}
	if tl[3].Body != "#NipNip global" || !tl[3].HasNipNip {
		t.Errorf("fourth should be #NipNip: got %s", tl[3].Body)
	}
}

func TestGetTimeline_NoDuplicate_PostInMentionAndFollow(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "a@a.com", Email)
	store.AddUser("bob", "b@b.com", Email)
	store.AddFollow("alice", "bob")

	addPost(store, "bob", "@alice hello", false, []string{"alice"}, at(12, 0, 1))

	tl := GetTimeline(store, "alice")
	if len(tl) != 1 {
		t.Errorf("expected 1 post (no duplicate), got %d", len(tl))
	}
}

func TestGetTimeline_SameTime_OrderByID_NewerFirst(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "a@a.com", Email)
	store.AddUser("bob", "b@b.com", Email)
	store.AddFollow("alice", "bob")

	same := at(12, 0, 0)
	addPost(store, "bob", "first", false, nil, same)
	addPost(store, "bob", "second", false, nil, same)
	addPost(store, "bob", "third", false, nil, same)

	tl := GetTimeline(store, "alice")
	if len(tl) != 3 {
		t.Fatalf("expected 3 posts, got %d", len(tl))
	}
	if tl[0].Body != "third" || tl[1].Body != "second" || tl[2].Body != "first" {
		t.Errorf("same time: expect newer (higher ID) first: got %s, %s, %s", tl[0].Body, tl[1].Body, tl[2].Body)
	}
}

func TestGetTimeline_FolloweeNipNip_InFollowSection(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "a@a.com", Email)
	store.AddUser("bob", "b@b.com", Email)
	store.AddFollow("alice", "bob")

	addPost(store, "bob", "#NipNip from bob", true, nil, at(12, 0, 1))

	tl := GetTimeline(store, "alice")
	if len(tl) != 1 {
		t.Errorf("expected 1 post, got %d", len(tl))
	}
	if tl[0].Body != "#NipNip from bob" {
		t.Errorf("got %s", tl[0].Body)
	}
}
