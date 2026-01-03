package repl

import (
	"fmt"
	"os"

	"github.com/sh4r10/pokedexcli/pokeapi"
)

func commandExit(config *pokeapi.PokeAPIConfig) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
