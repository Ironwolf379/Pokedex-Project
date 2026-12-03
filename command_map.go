package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const location_area_url = "https://pokeapi.co/api/v2/location-area/?limit=20"

func commandMapf(cfg *config) error {
	request_url := location_area_url

	if cfg.Next_location_url != "" {
		request_url = cfg.Next_location_url
	}

	req, err := http.NewRequest("GET", request_url, nil)
	if err != nil {
		return fmt.Errorf("Request for location areas failed: %v", err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("Request for location areas failed: %v", err)
	}

	defer resp.Body.Close()
	var respBody locationAreas
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		return fmt.Errorf("Request for location areas failed: %v", err)
	}

	cfg.Next_location_url = respBody.Next
	cfg.Prev_location_url = respBody.Previous

	for _, location := range respBody.Results {
		fmt.Printf("%s\n", location.Name)
	}

	return nil
}

func commandMapb(cfg *config) error {
	if cfg.Prev_location_url != "" {

		req, err := http.NewRequest("GET", cfg.Prev_location_url, nil)
		if err != nil {
			return fmt.Errorf("Request for location areas failed: %v", err)
		}

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("Request for location areas failed: %v", err)
		}

		defer resp.Body.Close()
		var respBody locationAreas
		if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
			return fmt.Errorf("Request for location areas failed: %v", err)
		}

		cfg.Next_location_url = respBody.Next
		cfg.Prev_location_url = respBody.Previous

		for _, location := range respBody.Results {
			fmt.Printf("%s\n", location.Name)
		}

	} else {
		fmt.Printf("you're on the first page\n")
	}

	return nil
}

type locationAreas struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"results"`
}
