package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) <= 0 {
		return fmt.Errorf("No location name recieved, use format: Command Location")
	}

	request_url := location_area_url + args[0]

	var respBody locationAreaInfo

	if val, ok := cfg.cache.Get(request_url); ok {
		if err := json.Unmarshal(val, &respBody); err != nil {
			return fmt.Errorf("Failed to unmarshal cached response: %v", err)
		}
	} else {
		req, err := http.NewRequest("GET", request_url, nil)
		if err != nil {
			return fmt.Errorf("Request for location area info failed: %v", err)
		}

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("Request for location area info failed: %v", err)
		}

		defer resp.Body.Close()
		if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
			return fmt.Errorf("Request for location area info failed: %v", err)
		}

		marshRespBody, err := json.Marshal(respBody)
		if err != nil {
			return fmt.Errorf("Failed to marshal response body for caching: %v", err)
		}
		cfg.cache.Add(request_url, marshRespBody)
	}

	fmt.Printf("Exploring %s...\n", respBody.Location.Name)
	for _, pokemon := range respBody.PokemonEncounters {
		fmt.Printf("%v\n", pokemon.Pokemon.Name)
	}

	return nil
}

type locationAreaInfo struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	GameIndex            int    `json:"game_index"`
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	Location struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Names []struct {
		Name     string `json:"name"`
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
			MaxChance        int `json:"max_chance"`
			EncounterDetails []struct {
				MinLevel int `json:"min_level"`
				MaxLevel int `json:"max_level"`
				Chance   int `json:"chance"`
				Method   struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				ConditionValues []any `json:"condition_values"`
				PokemonDetails  any   `json:"pokemon_details"`
			} `json:"encounter_details"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}
