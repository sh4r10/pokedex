package repl

import (
	"fmt"

	"github.com/sh4r10/pokedexcli/internal/pokeapi"
)

func commandExplore(config *pokeapi.PokeAPIConfig, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("invalid args for explore, usage: explore <location area>")
	}

	data, err := config.Client.GetPokemons(args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %v...\n", args[0])
	if len(data.PokemonEncounters) == 0 {
		fmt.Printf("No pokemons can be encountered at %v\n", args[0])
		return nil
	}

	fmt.Println("Found Pokemon:")
	for _, pokemon := range data.PokemonEncounters {
		fmt.Printf("- %v\n", pokemon.Pokemon.Name)
	}

	return nil
}
