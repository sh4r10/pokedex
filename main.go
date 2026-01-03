package main

import (
	"github.com/sh4r10/pokedexcli/pokeapi"
	"github.com/sh4r10/pokedexcli/repl"
)

func main() {
	client := pokeapi.CreateClient()
	config := pokeapi.PokeAPIConfig{
		Client: client,
	}
	repl.StartREPL(&config)
}
