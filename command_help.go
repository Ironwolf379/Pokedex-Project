package main

import "fmt"

func commandHelp(cfg *config, args ...string) error {
	fmt.Printf("Welcome to the Pokedex!\n")
	fmt.Printf("Usage:\n\n")

	for _, command := range cfg.commands {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}

	return nil
}
