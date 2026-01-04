package repl

import (
	"fmt"

	"github.com/sh4r10/pokedexcli/internal/pokeapi"
)

func commandInspect(config *pokeapi.PokeAPIConfig, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("invalid args for inspect, usage: inspect <pokemon>")
	}

	pokemonName := args[0]
	pokemon, ok := config.Pokedex[pokemonName]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}

	fmt.Printf("Name: %v\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)

	fmt.Println("Stats: ")

	for _, stat := range pokemon.Stats {
		fmt.Printf("-%v: %v\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types: ")
	for _, t := range pokemon.Types {
		fmt.Printf("- %v\n", t.Type.Name)
	}

	return nil
}
