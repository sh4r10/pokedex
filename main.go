package main

import (
	"github.com/sh4r10/pokedexcli/internal/pokeapi"
	"github.com/sh4r10/pokedexcli/internal/repl"
)

func main() {
	config := pokeapi.InitConfig()
	repl.StartREPL(&config)
}
