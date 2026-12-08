package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		inputString := cleanInput(scanner.Text())
		if len(inputString) == 0 {
			continue
		}
		command, exists := registry[inputString[0]]
		if exists {
			command.callback()
		} else {
			fmt.Print("Unknown command \n")
		}

	}
}
