package main

import (
	"fmt"
	"os"
	"phonebook/internal/app/client"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: ./pbclient <server-url>")
		os.Exit(1)
	}
	serverURL := os.Args[1]

	fmt.Println("================================")
	fmt.Println("📞 Welcome to the Phonebook App")
	fmt.Println("Connected to:", serverURL)
	fmt.Println("================================")

	client.NewClient(serverURL).Run()
}
