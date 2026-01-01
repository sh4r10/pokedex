package repl

import (
	"fmt"
)

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for key, value := range suppportedCommands {
		fmt.Printf("%s: %s\n", key, value.description)
	}

	return nil
}
