package phonebook

type APIResponse[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

type StorePhonebook struct {
	Firstname string   `json:"firstname" validate:"required,max=50"`
	Lastname  string   `json:"lastname" validate:"required,max=50"`
	Phones    []string `json:"phones" validate:"required,max=20"`
}

type UpdatePhonebook struct {
	ContactID int      `json:"contact_id" validate:"required"`
	Firstname string   `json:"firstname" validate:"required,max=50"`
	Lastname  string   `json:"lastname" validate:"required,max=50"`
	Phones    []string `json:"phones" validate:"required,max=20"`
}

type ListPhonebook struct {
	Needle string `json:"needle" validate:"omitempty,max=50"`
}

type PhoneBookOutput struct {
	ID        int      `json:"ID"`
	Firstname string   `json:"firstname"`
	Lastname  string   `json:"lastname"`
	Phones    []string `json:"phones"`
}
