package client

import (
	"bufio"
	"fmt"
	"phonebook/internal/pkg/phonebook"
	"phonebook/internal/pkg/validation"
	"regexp"
	"strconv"
	"strings"
)

type PhonebookUI struct {
	service *phonebook.Client
}

func NewPhonebookUI(service *phonebook.Client) PhonebookUI {
	return PhonebookUI{service: service}
}

func (ui *PhonebookUI) List(reader *bufio.Reader) {
	fmt.Print("Enter search text (leave empty to list all): ")
	needle, _ := reader.ReadString('\n')
	needle = strings.TrimSpace(needle)

	apiResp, err := ui.service.List(needle)
	if err != nil {
		fmt.Println("❌ Error:", err)
		return
	}

	if len(apiResp) == 0 {
		fmt.Println("📭 No contacts found.")
		return
	}

	fmt.Println("\n📒 Contacts:")
	showPhonebook(apiResp)
}

func (ui *PhonebookUI) Create(reader *bufio.Reader) {
	fmt.Print("First name: ")
	first, _ := reader.ReadString('\n')
	first = strings.TrimSpace(first)

	fmt.Print("Last name: ")
	last, _ := reader.ReadString('\n')
	last = strings.TrimSpace(last)

	fmt.Print("Phones (comma separated): ")
	rawPhones, _ := reader.ReadString('\n')
	rawPhones = strings.TrimSpace(rawPhones)

	var phones []string
	for _, p := range strings.Split(rawPhones, ",") {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" && validation.IsValidPhone(trimmed) {
			phones = append(phones, trimmed)
		}
	}

	if len(phones) == 0 {
		fmt.Println("❌ At least one valid phone required")
		return
	}

	resp, err := ui.service.Create(phonebook.StorePhonebook{
		Firstname: first,
		Lastname:  last,
		Phones:    phones,
	})
	if err != nil {
		fmt.Println("❌ Error:", err)
		return
	}

	showPhonebook([]phonebook.PhoneBookOutput{resp})
}

func (ui *PhonebookUI) Update(reader *bufio.Reader) {
	fmt.Print("Enter contact ID: ")
	idInput, _ := reader.ReadString('\n')
	idInput = strings.TrimSpace(idInput)
	contactID, err := strconv.Atoi(idInput)
	if err != nil {
		fmt.Println("❌ Invalid ID")
		return
	}

	currentResp, err := ui.service.Show(contactID)
	if err != nil {
		fmt.Println("❌ Error:", err)
		return
	}
	current := currentResp

	fmt.Printf("Current firstname: %s\n", current.Firstname)
	fmt.Print("Enter new firstname (leave empty to keep current): ")
	firstName, _ := reader.ReadString('\n')
	firstName = strings.TrimSpace(firstName)
	if firstName == "" {
		firstName = current.Firstname
	}

	fmt.Printf("Current lastname: %s\n", current.Lastname)
	fmt.Print("Enter new lastname (leave empty to keep current): ")
	lastName, _ := reader.ReadString('\n')
	lastName = strings.TrimSpace(lastName)
	if lastName == "" {
		lastName = current.Lastname
	}

	fmt.Printf("Current phones: %s\n", strings.Join(current.Phones, ", "))
	fmt.Print("Enter new phones (comma separated, leave empty to keep current): ")
	phonesInput, _ := reader.ReadString('\n')
	phonesInput = strings.TrimSpace(phonesInput)

	var phones []string
	if phonesInput == "" {
		phones = current.Phones
	} else {
		rawPhones := strings.Split(phonesInput, ",")
		phoneRegex := regexp.MustCompile(`^[0-9+\-]+$`)
		for _, p := range rawPhones {
			trimmed := strings.TrimSpace(p)
			if trimmed == "" {
				continue
			}
			if !phoneRegex.MatchString(trimmed) {
				fmt.Printf("❌ Invalid phone number format: %s\n", trimmed)
				return
			}
			phones = append(phones, trimmed)
		}
		if len(phones) == 0 {
			fmt.Println("❌ You must enter at least one valid phone number")
			return
		}
	}

	// Build payload
	payload := phonebook.UpdatePhonebook{
		ContactID: contactID,
		Firstname: firstName,
		Lastname:  lastName,
		Phones:    phones,
	}

	resp, err := ui.service.Update(payload)
	if err != nil {
		fmt.Println("❌ Error:", err)
	}

	fmt.Println("✅ Updated:")
	showPhonebook([]phonebook.PhoneBookOutput{resp})
}

func showPhonebook(output []phonebook.PhoneBookOutput) {
	for _, c := range output {
		phones := strings.Join(c.Phones, ", ")
		fmt.Printf("%d : %s %s [%s]\n",
			c.ID,
			c.Firstname,
			c.Lastname,
			phones,
		)
	}
}
