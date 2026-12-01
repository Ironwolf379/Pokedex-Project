package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	loweredText := strings.ToLower(text)     //lowercase the input text
	splitText := strings.Fields(loweredText) //split the text into words, removing any extra whitespace

	return splitText
}

func startRepl() {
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
		command, exists := getCommands()[inputWords[0]]
		if !exists {
			fmt.Printf("Unknown command\n")
		} else {
			err := command.callback()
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
	callback    func() error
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
	}
}
