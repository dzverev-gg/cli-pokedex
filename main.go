package main

import (
	"fmt"
	"os"
)

func main() {
	err := startRepl()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Something went wrong. Error: %v \n", err)
		os.Exit(1)
	}
}
