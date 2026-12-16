package main

import (
	"fmt"
	"os"
)

func main() {
	cfg := config{
		registry: map[string]cliCommand{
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
		},
	}
	err := startRepl(&cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Something went wrong. Error: %v \n", err)
		os.Exit(1)
	}
}
