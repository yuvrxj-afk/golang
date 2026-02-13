package main

import (
	"fmt"
	"go-1/models"
)

func main() {
	bob := models.User{ID: 1, Name: "Bob", Email: "bob@eg.com"}
	fmt.Println("1. Initial state")
	bob.Display()

	bob.UpdateEmail("bob3@eg.com")
	fmt.Println("2. second state")
	_, err := bob.UpdateEmail("")
	if err != nil {
		fmt.Println("Error:", err)
	}
	bob.Display()
	bob.ResetName()
	fmt.Println("3. third state")
	bob.Display()

}
