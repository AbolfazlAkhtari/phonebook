package phonebook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type Client struct {
	serverURL string
	client    *http.Client
}

func NewClient(serverURL string) *Client {
	return &Client{
		serverURL: serverURL,
		client:    &http.Client{},
	}
}

func (s *Client) List(needle string) ([]PhoneBookOutput, error) {
	url := fmt.Sprintf("%s/phonebook?needle=%s", s.serverURL, needle)
	resp, err := s.client.Get(url)
	if err != nil {
		return []PhoneBookOutput{}, fmt.Errorf("sending request error : %v", err)
	}
	defer resp.Body.Close()

	var apiResp APIResponse[[]PhoneBookOutput]
	err = json.NewDecoder(resp.Body).Decode(&apiResp)
	if err != nil {
		return []PhoneBookOutput{}, fmt.Errorf("decoding error : %v - %v", resp.StatusCode, err)
	}

	if resp.StatusCode != 200 {
		fmt.Printf("⚠️ Server error: %s\n", apiResp.Message)
		return []PhoneBookOutput{}, fmt.Errorf("server error : %v - %v", resp.StatusCode, apiResp.Message)
	}

	return apiResp.Data, err
}

func (s *Client) Show(contactID int) (PhoneBookOutput, error) {
	url := fmt.Sprintf("%s/phonebook/%d", s.serverURL, contactID)
	resp, err := http.Get(url)
	if err != nil {
		return PhoneBookOutput{}, fmt.Errorf("sending request error : %v", err)
	}
	defer resp.Body.Close()

	var apiResp APIResponse[PhoneBookOutput]
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return PhoneBookOutput{}, fmt.Errorf("decoding error : %v - %v", resp.StatusCode, err)
	}

	if apiResp.Code != 200 {
		return PhoneBookOutput{}, fmt.Errorf("server error : %v - %v", resp.StatusCode, apiResp.Message)
	}

	return apiResp.Data, nil
}

func (s *Client) Create(payload StorePhonebook) (PhoneBookOutput, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return PhoneBookOutput{}, fmt.Errorf("marshal error : %v", err)
	}

	url := fmt.Sprintf("%s/phonebook", s.serverURL)
	resp, err := s.client.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return PhoneBookOutput{}, fmt.Errorf("sending request error : %v", err)
	}
	defer resp.Body.Close()

	var apiResp APIResponse[PhoneBookOutput]
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return PhoneBookOutput{}, fmt.Errorf("decoding error : %v - %v", resp.StatusCode, err)
	}

	if apiResp.Code != 201 {
		return PhoneBookOutput{}, fmt.Errorf("server error : %v - %v", resp.StatusCode, apiResp.Message)
	}

	return apiResp.Data, err
}

func (s *Client) Update(payload UpdatePhonebook) (PhoneBookOutput, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return PhoneBookOutput{}, fmt.Errorf("marshal error : %v", err)
	}

	url := fmt.Sprintf("%s/phonebook", s.serverURL)
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(body))
	if err != nil {
		return PhoneBookOutput{}, fmt.Errorf("creating url error : %v", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return PhoneBookOutput{}, fmt.Errorf("sending request error : %v", err)
	}
	defer resp.Body.Close()

	var apiResp APIResponse[PhoneBookOutput]
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return PhoneBookOutput{}, fmt.Errorf("decoding error : %v - %v", resp.StatusCode, err)
	}

	if apiResp.Code != 200 {
		return PhoneBookOutput{}, fmt.Errorf("server error : %v - %v", resp.StatusCode, apiResp.Message)
	}

	return apiResp.Data, err
}
