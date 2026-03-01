package main

import "fmt"

func SignUp(store *Store, handle, contact string, contactType ContactType) {
	store.AddUser(handle, contact, contactType)
	switch contactType {
	case SMS:
		fmt.Println("an SMS was sent")
	default:
		fmt.Println("an email was sent")
	}
}
