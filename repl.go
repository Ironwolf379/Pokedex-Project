package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Ironwolf379/Pokedex-Project/internal/pokecache"
)

const basePokiapiURL = "https://pokeapi.co/api/v2/"
const location_area_url = basePokiapiURL + "location-area/"
const commandReturnLimit = "?limit=20"
const pokemonURL = basePokiapiURL + "pokemon/"

func cleanInput(text string) []string {
	loweredText := strings.ToLower(text)     //lowercase the input text
	splitText := strings.Fields(loweredText) //split the text into words, removing any extra whitespace

	return splitText
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		inputWords := cleanInput(input)
		if len(inputWords) == 0 {
			continue
		}
		command, exists := cfg.commands[inputWords[0]]
		if !exists {
			fmt.Printf("Unknown command\n")
		} else {
			err := command.callback(cfg, inputWords[1:]...)
			if err != nil {
				fmt.Printf("Error executing command: %s\n", err)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading input: %s\n", err)
	}
}

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, args ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the names of 20 location areas in the Pokemon world",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of 20 previous location areas in the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Display the names of all Pokémon found in that area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempts to catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspects a caught Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Lists all Pokemon in Pokedex",
			callback:    CommandPokedex,
		},
	}
}

type config struct {
	commands map[string]cliCommand

	Next_location_url string
	Prev_location_url string

	cache pokecache.Cache

	pokedex map[string]pokemonInfo
}
