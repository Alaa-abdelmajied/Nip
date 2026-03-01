package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var mentionRx = regexp.MustCompile(`@(\w+)`)

const nipNipTag = "#NipNip"

func CreatePost(store *Store, authorHandle, body string) {
	mentioned := parseMentions(body)
	hasNipNip := strings.Contains(body, nipNipTag)

	p := &Post{
		Author:    authorHandle,
		Body:      body,
		CreatedAt: time.Now(),
		HasNipNip: hasNipNip,
		Mentioned: mentioned,
	}
	store.AddPost(p)

	for _, h := range mentioned {
		fmt.Printf("push notification sent to @%s\n", h)
	}
}

func parseMentions(body string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, m := range mentionRx.FindAllStringSubmatch(body, -1) {
		if len(m) >= 2 && !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}
