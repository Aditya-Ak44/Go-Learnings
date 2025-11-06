package main

import (
	"fmt"
	"strings"
)

func main() {
	var conferencename = "Go Conference"
	const conferenceTickets int = 50
	var remainingTickets uint = 50
	var bookings []string
	fmt.Println("Welcome to ", conferencename, "our booking application")
	fmt.Println(" Get your tickets for Go Conference")
	for {
		var firstName string
		var lastName string
		var email string
		var userTickets uint
		fmt.Println("Enter your First Name")
		fmt.Scan(&firstName)
		fmt.Println("Enter your Last Name")
		fmt.Scan(&lastName)
		fmt.Println("Enter your email")
		fmt.Scan(&email)

		fmt.Println("Enter number of tickets:")
		fmt.Scan(&userTickets)
		bookings = append(bookings, firstName+" "+lastName)
		remainingTickets -= userTickets
		fmt.Printf("Hii %v %v, Thank you for booking %v tickets. You will receive confirmation email at %v \n", firstName, lastName, userTickets, email)
		fmt.Printf("remaining tickets for the conference is %v\n", remainingTickets)

		firstNames := []string{}
		for _, booking := range bookings {
			var names = strings.Fields(booking)

			firstNames = append(firstNames, names[0])
		}
		fmt.Printf("First Names in our bookings are %v\n", firstNames)
		fmt.Printf("Bookings are %v", bookings)
	}

}
