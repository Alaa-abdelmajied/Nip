package main

import (
	"fmt"
	"sort"
)

func sortedHandles(store *Store) []string {
	h := store.AllHandles()
	sort.Strings(h)
	return h
}

func GetTimeline(store *Store, handle string) []*Post {
	posts := store.AllPosts()
	followees := store.Followees(handle)

	seen := make(map[int]bool)
	var out []*Post

	// Mentions
	var mentionPosts []*Post
	for _, p := range posts {
		for _, m := range p.Mentioned {
			if m == handle {
				mentionPosts = append(mentionPosts, p)
				break
			}
		}
	}
	sort.Slice(mentionPosts, func(i, j int) bool {
		if !mentionPosts[i].CreatedAt.Equal(mentionPosts[j].CreatedAt) {
			return mentionPosts[i].CreatedAt.After(mentionPosts[j].CreatedAt)
		}
		return mentionPosts[i].ID > mentionPosts[j].ID // same time: newer (higher ID) first
	})
	for _, p := range mentionPosts {
		out = append(out, p)
		seen[p.ID] = true
	}

	// Followee posts
	var followPosts []*Post
	for _, p := range posts {
		if seen[p.ID] {
			continue
		}
		if followees[p.Author] {
			followPosts = append(followPosts, p)
		}
	}
	sort.Slice(followPosts, func(i, j int) bool {
		if !followPosts[i].CreatedAt.Equal(followPosts[j].CreatedAt) {
			return followPosts[i].CreatedAt.After(followPosts[j].CreatedAt)
		}
		return followPosts[i].ID > followPosts[j].ID
	})
	for _, p := range followPosts {
		out = append(out, p)
		seen[p.ID] = true
	}

	// #NipNip posts
	var nipPosts []*Post
	for _, p := range posts {
		if seen[p.ID] {
			continue
		}
		if p.HasNipNip {
			nipPosts = append(nipPosts, p)
		}
	}
	sort.Slice(nipPosts, func(i, j int) bool {
		if !nipPosts[i].CreatedAt.Equal(nipPosts[j].CreatedAt) {
			return nipPosts[i].CreatedAt.After(nipPosts[j].CreatedAt)
		}
		return nipPosts[i].ID > nipPosts[j].ID
	})
	for _, p := range nipPosts {
		out = append(out, p)
		seen[p.ID] = true
	}

	return out
}

func PrintTimeline(store *Store, handle string) {
	fmt.Printf("=== Timeline for @%s ===\n", handle)
	for _, p := range GetTimeline(store, handle) {
		fmt.Printf("[%s] @%s: %s\n", p.CreatedAt.Format("15:04:05"), p.Author, p.Body)
	}
	fmt.Println()
}

func PrintAllTimelines(store *Store) {
	for _, handle := range sortedHandles(store) {
		PrintTimeline(store, handle)
	}
}
