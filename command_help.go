package main

import (
	"fmt"
)

func commandHelp() error {
	fmt.Print("Welcome to the Pokedex!\n")
	fmt.Print("Usage: \n\n")
	for name, details := range registry {
		fmt.Printf("%s: %s\n", name, details.description)
	}
	return nil
}
