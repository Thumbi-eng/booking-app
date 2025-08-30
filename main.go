package main

import (
	"fmt"
	"strings"
	"booking-app/helper"
)

func main() {
	conferenceName := "Go conference"
	const conferenceTickets = 50
	var remainingTickets uint = 50
	bookings := []string{}

	greetusers(conferenceName, conferenceTickets, remainingTickets)

	// for loop to iterate over the remaining tickets
	for {
		firstName, lastName, email, userTickets := getUserInput()

		isValidName, isValidEmail, isValidTicketNumber := helper.ValidateUserInput(firstName, lastName, email, userTickets, remainingTickets)

		if isValidName && isValidEmail && isValidTicketNumber {

			remainingTickets = remainingTickets - userTickets
			bookings = append(bookings, firstName+" "+lastName)
			fmt.Printf("Thank you %v %v for booking %v tickets. You will receive a confirmation email at %v.\n", firstName, lastName, userTickets, email)
			fmt.Printf("%v tickets remaining for %v\n", remainingTickets, conferenceName)

			// print firstname function
			firstNames := getFirstNames(bookings)
			fmt.Printf("The first names of bookings are: %v\n", firstNames)

			if remainingTickets == 0 {

				fmt.Println("Our conference is booked out. Come back next year!")
				break
			}
		} else {
			if !isValidName {
				fmt.Println("Your first name and last name must be at least 2 characters long.")
			}
			if !isValidEmail {
				fmt.Println("Your email address is not valid.")
			}
			if !isValidTicketNumber {
				fmt.Println("You can only book between 1 and", remainingTickets, "tickets.")
			}
			fmt.Println("Please try again.")

		}
	}
}

func greetusers(confName string, conferenceTickets uint, remainingTickets uint) {
	fmt.Printf("Welcome to the, %v boookings app", confName)

	fmt.Printf("we have a total of, %v, tickets for sale, and, %v, are still available", conferenceTickets, remainingTickets)
}

func getFirstNames(bookings []string) []string {
	firstNames := []string{}
	for _, booking := range bookings {
		names := strings.Fields(booking)
		firstNames = append(firstNames, names[0])
	}

	return firstNames
}


func getUserInput() (string, string, string, uint) {
	var firstName string
	var lastName string
	var email string
	var userTickets uint

	// Ask for user name
	fmt.Println("Enter your firstname:")
	fmt.Scan(&firstName)

	fmt.Println("Enter your lastname:")
	fmt.Scan(&lastName)

	fmt.Println("Enter your email:")
	fmt.Scan(&email)

	fmt.Println("Enter number of tickets:")
	fmt.Scan(&userTickets)
	return firstName, lastName, email, userTickets
}
