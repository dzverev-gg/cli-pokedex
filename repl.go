package main

import (
	"os"
	"fmt"
	"bufio"
	"strings"
)

func cleanInput(text string) []string {
	loweredText := strings.ToLower(text)
	result := strings.Fields(loweredText)

	return result
}

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

var registry map[string]cliCommand

func startRepl() error {

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		stringReturned := scanner.Scan()
		if scanner.Err() != nil {
			return scanner.Err()
		}
		if !stringReturned {
			fmt.Println("EOF received, exiting the program." )
			os.Exit(0)
		}
		inputString := cleanInput(scanner.Text())
		if len(inputString) == 0 {
			continue
		}
		command, exists := registry[inputString[0]]
		if exists {
			err := command.callback()
			if err != nil {
				fmt.Println(err)
				continue
			}
		} else {
			fmt.Print("Unknown command \n")
		}

	}
}

func init() {
	registry = map[string]cliCommand{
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
