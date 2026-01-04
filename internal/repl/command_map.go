package repl

import (
	"fmt"

	"github.com/sh4r10/pokedexcli/internal/pokeapi"
)

func commandMapNext(config *pokeapi.PokeAPIConfig, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("unknown argument(s) for map: %v", args)
	}

	response, err := config.Client.GetLocationAreas(config.LocationAreaNextURL)
	if err != nil {
		return fmt.Errorf("An error occured while fetching data: %w", err)
	}

	config.LocationAreaNextURL = response.Next
	config.LocationAreaPrevURL = response.Previous

	for _, area := range response.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandMapPrevious(config *pokeapi.PokeAPIConfig, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("unknown argument(s) for mapb: %v", args)
	}

	if config.LocationAreaPrevURL == nil {
		fmt.Println("You're on the first page")
		return nil
	}

	response, err := config.Client.GetLocationAreas(config.LocationAreaPrevURL)
	if err != nil {
		return fmt.Errorf("An error occured while fetching data: %w", err)
	}

	config.LocationAreaPrevURL = response.Previous
	config.LocationAreaNextURL = response.Next

	for _, area := range response.Results {
		fmt.Println(area.Name)
	}

	return nil
}
