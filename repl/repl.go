package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

var suppportedCommands = map[string]cliCommand{}

func StartREPL() {
	scanner := bufio.NewScanner(os.Stdin)

	suppportedCommands = map[string]cliCommand{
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

		err := command.callback()
		if err != nil {
			fmt.Println("An error occured while executing the command")
			continue
		}
	}
}

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)
	return strings.Fields(lowered)
}
