# Nip

A small microblogging engine similar to Twitter. You sign up with email or SMS for OTP, follow people, post, get timelines. Mentions send notification, and if you add `#NipNip` to a post it shows up on everyone’s timeline.

Written in **Go**, using only the standard library.

## What’s in the repo

```
Nip/
├── README.md
├── go.mod
├── main.go         ← runs the demo scenario
├── domain.go       ← User, Post, Follow, ContactType
├── store.go        ← in-memory store (users, posts, follows)
├── auth.go         ← SignUp
├── post.go         ← Create post
├── timeline.go     ← build and print timelines
├── store_test.go
├── post_test.go
├── auth_test.go
└── timeline_test.go
```

## How to run

You need Go 1.26 or newer. In the project folder:

```bash
go build -o nip .
./nip
```

Or skip the binary and just:

```bash
go run .
```

## How to run the tests

From the project root:

```bash
go test ./...
```
