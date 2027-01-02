package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/carlitouz/pokedexcli/internal/pokeapi"
	"github.com/carlitouz/pokedexcli/internal/pokemon"
)

type config struct {
	commands      map[string]cliCommand
	pokeapiClient pokeapi.Client
	nextUrl       *string
	previousUrl   *string
	pokedex       map[string]pokemon.Pokemon
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		_ = scanner.Err()

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		command, exists := cfg.commands[commandName]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}
		err := command.callback(cfg, args...)
		if err != nil {
			fmt.Println(err)
		}

	}
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

// Generate the commands accepted in the program
func getCommands() map[string]cliCommand {
	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 locations",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore <location>",
			description: "Explore a location.",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon name>",
			description: "Catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect one of your caught Pokemons",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List of your caught Pokemons",
			callback:    commandPokedex,
		},
	}
	return commands
}

func cleanInput(text string) []string {
	words := strings.Fields(strings.ToLower((text)))
	return words
}
