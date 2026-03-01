package main

import "time"

type ContactType string

const (
	Email ContactType = "email"
	SMS   ContactType = "sms"
)

type User struct {
	Handle      string
	Contact     string
	ContactType ContactType
	CreatedAt   time.Time
}

type Post struct {
	ID         int
	Author     string
	Body       string
	CreatedAt  time.Time
	HasNipNip  bool
	Mentioned  []string
}

type Follow struct {
	Follower string
	Followee string
}
