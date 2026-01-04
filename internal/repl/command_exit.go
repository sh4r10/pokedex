package repl

import (
	"fmt"
	"os"

	"github.com/sh4r10/pokedexcli/internal/pokeapi"
)

func commandExit(config *pokeapi.PokeAPIConfig, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("unknown argument(s) for exit: %v", args)
	}
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
