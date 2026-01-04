package repl

import (
	"fmt"

	"github.com/sh4r10/pokedexcli/internal/pokeapi"
)

func commandPokedex(config *pokeapi.PokeAPIConfig, args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("unknown argument(s) for pokedex: %v", args)
	}

	fmt.Println("Your Pokedex:")

	for _, p := range config.Pokedex {
		fmt.Printf("- %v\n", p.Name)
	}

	return nil
}
