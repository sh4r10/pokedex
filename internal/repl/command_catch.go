package repl

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/sh4r10/pokedexcli/internal/pokeapi"
)

func commandCatch(config *pokeapi.PokeAPIConfig, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("invalid args for catch, usage: catch <pokemon>")
	}

	pokemonName := args[0]
	pokemon, err := config.Client.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %v...\n", pokemonName)

	// a logistic function to have better catching algorithm
	// P(catch)=1/(1+e(x−m)/s1)
	experience := float64(pokemon.BaseExperience)
	midpoint := 100.0
	scale := 40.0
	denominator := 1 + math.Pow(math.E, (experience-midpoint)/scale)
	catchP := 1 / denominator

	chance := rand.Int() % 100

	if chance < int(catchP*100) {
		config.Pokedex[pokemonName] = pokemon
		fmt.Printf("%v was caught!\n", pokemonName)
		fmt.Println("you may now inspect it with the inspect command")
		return nil
	}

	fmt.Printf("%v escaped!\n", pokemonName)
	return nil
}
