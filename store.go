package main

import (
	"sync"
	"time"
)

type Store struct {
	mu      sync.RWMutex
	users   map[string]*User
	posts   []*Post
	follows map[string]map[string]bool // follower -> set of followees
}

func NewStore() *Store {
	return &Store{
		users:   make(map[string]*User),
		posts:   nil,
		follows: make(map[string]map[string]bool),
	}
}

func (s *Store) AddUser(handle, contact string, contactType ContactType) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.users[handle]; exists {
		return
	}
	s.users[handle] = &User{
		Handle:      handle,
		Contact:     contact,
		ContactType: contactType,
		CreatedAt:   time.Now(),
	}
}

func (s *Store) GetUser(handle string) *User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.users[handle]
}

func (s *Store) AddFollow(follower, followee string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.follows[follower] == nil {
		s.follows[follower] = make(map[string]bool)
	}
	s.follows[follower][followee] = true
}

func (s *Store) Followees(handle string) map[string]bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m := s.follows[handle]
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]bool, len(m))
	for h := range m {
		out[h] = true
	}
	return out
}

func (s *Store) AddPost(p *Post) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = len(s.posts) + 1
	s.posts = append(s.posts, p)
}

func (s *Store) AllPosts() []*Post {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Post, len(s.posts))
	copy(out, s.posts)
	return out
}

func (s *Store) AllHandles() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]string, 0, len(s.users))
	for h := range s.users {
		out = append(out, h)
	}
	return out
}
