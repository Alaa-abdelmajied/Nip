package main

func main() {
	store := NewStore()

	// @trump signs up using the email: trump@gmail.com for OTP
	SignUp(store, "trump", "trump@gmail.com", Email)

	// @obama signs up using SMS (+1-111-1111) for OTP
	SignUp(store, "obama", "+1-111-1111", SMS)

	// @hillary signs up using the email: hillary@hillary-dyndns.net
	SignUp(store, "hillary", "hillary@hillary-dyndns.net", Email)

	// @obama follows both @hillary and @trump
	store.AddFollow("obama", "hillary")
	store.AddFollow("obama", "trump")

	// @hillary follows @trump
	store.AddFollow("hillary", "trump")

	// @trump "posts": "I like this Nip thing!"
	CreatePost(store, "trump", "I like this Nip thing!")

	// @obama posts: "I agree"
	CreatePost(store, "obama", "I agree")

	// @trump "posts": "I'm a goofy goober"
	CreatePost(store, "trump", "I'm a goofy goober")

	// @obama posts: "@trump we're all goofy goobers"
	CreatePost(store, "obama", "@trump we're all goofy goobers")

	// Print @trump timeline to the standard output
	PrintTimeline(store, "trump")

	// @trump follows @obama
	store.AddFollow("trump", "obama")

	// @obama posts: "Nip rocks"
	CreatePost(store, "obama", "Nip rocks")

	// @trump posts: "@obama that's 1 thing we can agree on"
	CreatePost(store, "trump", "@obama that's 1 thing we can agree on")

	// @hillary posts: "#NipNip Hooray"
	CreatePost(store, "hillary", "#NipNip Hooray")

	// Print all users timelines to the standard output
	PrintAllTimelines(store)
}
