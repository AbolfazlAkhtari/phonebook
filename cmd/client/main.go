package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println(os.Args)
	if len(os.Args) < 2 {
		fmt.Println("Usage: ./pbclient <server-url>")
		os.Exit(1)
	}
	serverURL := os.Args[1]

	fmt.Println("================================")
	fmt.Println("📞 Welcome to the Phonebook App")
	fmt.Println("Connected to:", serverURL)
	fmt.Println("================================")

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nChoose an option:")
		fmt.Println("1. List contacts")
		fmt.Println("2. Create a contact")
		fmt.Println("3. Update a contact")
		fmt.Println("4. Exit")

		fmt.Print("Enter choice: ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			listContacts(serverURL)
		case "2":
			createContact(serverURL, reader)
		case "3":
			updateContact(serverURL, reader)
		case "4":
			fmt.Println("Goodbye 👋")
			os.Exit(0)
		default:
			fmt.Println("Invalid choice, try again.")
		}
	}
}

func listContacts(serverURL string) {
	fmt.Println("👉 Listing contacts from", serverURL)
	// TODO: Call server API to fetch contacts
}

func createContact(serverURL string, reader *bufio.Reader) {
	fmt.Println("👉 Creating a new contact")

	fmt.Print("Enter first name: ")
	firstName, _ := reader.ReadString('\n')

	fmt.Print("Enter last name: ")
	lastName, _ := reader.ReadString('\n')

	fmt.Print("Enter phone number: ")
	phone, _ := reader.ReadString('\n')

	// TODO: Send POST request to server
	fmt.Printf("New contact created: %s %s (%s)\n",
		strings.TrimSpace(firstName),
		strings.TrimSpace(lastName),
		strings.TrimSpace(phone),
	)
}

func updateContact(serverURL string, reader *bufio.Reader) {
	fmt.Println("👉 Updating a contact")

	fmt.Print("Enter contact ID: ")
	id, _ := reader.ReadString('\n')

	fmt.Print("Enter new phone number: ")
	phone, _ := reader.ReadString('\n')

	// TODO: Send PUT/PATCH request to server
	fmt.Printf("Contact %s updated with new phone %s\n",
		strings.TrimSpace(id),
		strings.TrimSpace(phone),
	)
}
