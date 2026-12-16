package main

import (
	"bufio"
	"fmt"
	"os"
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
	callback    func(*config) error
}

type config struct {
	registry map[string]cliCommand
}

func startRepl(cfg *config) error {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		stringReturned := scanner.Scan()
		if scanner.Err() != nil {
			return scanner.Err()
		}
		if !stringReturned {
			fmt.Println("EOF received, exiting the program.")
			os.Exit(0)
		}
		inputString := cleanInput(scanner.Text())
		if len(inputString) == 0 {
			continue
		}
		command, exists := cfg.registry[inputString[0]]
		if exists {
			err := command.callback(cfg)
			if err != nil {
				fmt.Println(err)
				continue
			}
		} else {
			fmt.Print("Unknown command \n")
		}

	}
}
