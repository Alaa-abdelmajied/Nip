package main

import (
	"testing"
)

func TestCreatePost_ParsesSingleMention(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "a@a.com", Email)

	CreatePost(store, "alice", "hey @bob hello")

	posts := store.AllPosts()
	if len(posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(posts))
	}
	p := posts[0]
	if len(p.Mentioned) != 1 || p.Mentioned[0] != "bob" {
		t.Errorf("Mentioned: got %v", p.Mentioned)
	}
}

func TestCreatePost_ParsesMultipleMentions(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "a@a.com", Email)

	CreatePost(store, "alice", "@bob and @carol check this")

	posts := store.AllPosts()
	if len(posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(posts))
	}
	p := posts[0]
	if len(p.Mentioned) != 2 {
		t.Errorf("Mentioned: got %v", p.Mentioned)
	}
	seen := map[string]bool{}
	for _, h := range p.Mentioned {
		seen[h] = true
	}
	if !seen["bob"] || !seen["carol"] {
		t.Errorf("Mentioned should contain bob and carol: %v", p.Mentioned)
	}
}

func TestCreatePost_DeduplicatesSameMention(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "a@a.com", Email)

	CreatePost(store, "alice", "@bob yes @bob agreed")

	posts := store.AllPosts()
	if len(posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(posts))
	}
	p := posts[0]
	if len(p.Mentioned) != 1 || p.Mentioned[0] != "bob" {
		t.Errorf("Mentioned should dedupe: got %v", p.Mentioned)
	}
}

func TestCreatePost_SetsHasNipNip(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "a@a.com", Email)

	CreatePost(store, "alice", "Hello #NipNip world")

	posts := store.AllPosts()
	if len(posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(posts))
	}
	if !posts[0].HasNipNip {
		t.Error("expected HasNipNip true")
	}
}

func TestCreatePost_NoNipNip_WhenAbsent(t *testing.T) {
	store := NewStore()
	store.AddUser("alice", "a@a.com", Email)

	CreatePost(store, "alice", "Just a normal post")

	posts := store.AllPosts()
	if len(posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(posts))
	}
	if posts[0].HasNipNip {
		t.Error("expected HasNipNip false")
	}
}
