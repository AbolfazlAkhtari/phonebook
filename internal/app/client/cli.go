package client

import (
	"bufio"
	"fmt"
	"os"
	"phonebook/internal/pkg/phonebook"
	"strings"
)

type Client struct {
	ui PhonebookUI
}

func NewClient(serverURL string) Client {
	return Client{
		ui: NewPhonebookUI(phonebook.NewClient(serverURL)),
	}
}

func (c Client) Run() {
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
			c.ui.List(reader)
		case "2":
			c.ui.Create(reader)
		case "3":
			c.ui.Update(reader)
		case "4":
			fmt.Println("Goodbye 👋")
			os.Exit(0)
		default:
			fmt.Println("Invalid choice, try again.")
		}
	}
}
