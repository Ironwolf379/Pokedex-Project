package main

import "fmt"

func CommandPokedex(cfg *config, args ...string) error {
	fmt.Printf("Your Pokedex:\n")
	for name := range cfg.pokedex {
		fmt.Printf(" - %v\n", name)
	}

	return nil
}
