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

	//Check cache for requested url, unmarshal cached result if found else make new http request
	var respBody locationAreas
	if val, ok := cfg.cache.Get(request_url); ok {
		if err := json.Unmarshal(val, &respBody); err != nil {
			return fmt.Errorf("Failed to unmarshal cached response: %v", err)
		}
	} else {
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
		if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
			return fmt.Errorf("Request for location areas failed: %v", err)
		}

		marshRespBody, err := json.Marshal(respBody)
		if err != nil {
			return fmt.Errorf("Failed to marshal response body for caching: %v", err)
		}
		cfg.cache.Add(request_url, marshRespBody)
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
		var respBody locationAreas
		if val, ok := cfg.cache.Get(cfg.Prev_location_url); ok {
			if err := json.Unmarshal(val, &respBody); err != nil {
				return fmt.Errorf("Failed to unmarshal cached response: %v", err)
			}
		} else {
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
			if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
				return fmt.Errorf("Request for location areas failed: %v", err)
			}

			marshRespBody, err := json.Marshal(respBody)
			if err != nil {
				return fmt.Errorf("Failed to marshal response body for caching: %v", err)
			}
			cfg.cache.Add(cfg.Prev_location_url, marshRespBody)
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
