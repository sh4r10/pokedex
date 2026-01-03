package repl

import (
	"fmt"

	"github.com/sh4r10/pokedexcli/pokeapi"
)

func commandHelp(config *pokeapi.PokeAPIConfig) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for key, value := range suppportedCommands {
		fmt.Printf("%s: %s\n", key, value.description)
	}

	return nil
}
