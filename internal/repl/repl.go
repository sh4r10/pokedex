package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/sh4r10/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(config *pokeapi.PokeAPIConfig, args []string) error
}

var suppportedCommands = map[string]cliCommand{}

func StartREPL(config *pokeapi.PokeAPIConfig) {
	scanner := bufio.NewScanner(os.Stdin)

	suppportedCommands = map[string]cliCommand{
		"pokedex": {
			name:        "pokedex",
			description: "View the contents of the pokedex",
			callback:    commandPokedex,
		},
		"inspect": {
			name:        "inspect <pokemon>",
			description: "View information about a pokemon that has been caught",
			callback:    commandInspect,
		},
		"catch": {
			name:        "catch <pokemon>",
			description: "Attempt to catch a pokemon by throwing a pokeball at it",
			callback:    commandCatch,
		},
		"explore": {
			name:        "explore <location area>",
			description: "List the encounterable pokemons at a location",
			callback:    commandExplore,
		},
		"map": {
			name:        "map",
			description: "Show the next 20 location areas",
			callback:    commandMapNext,
		},
		"mapb": {
			name:        "mapb",
			description: "Show the previous 20 location areas",
			callback:    commandMapPrevious,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Print the help message",
			callback:    commandHelp,
		},
	}

	for {
		fmt.Print("Pokedex > ")

		scanSuccessful := scanner.Scan()
		if !scanSuccessful {
			fmt.Println("Could not read input")
			break
		}

		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		command, ok := suppportedCommands[input[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback(config, input[1:])
		if err != nil {
			fmt.Println(err)
			continue
		}
	}
}

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)
	return strings.Fields(lowered)
}
