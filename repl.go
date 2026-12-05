package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/ManuelTavera/pokedexcli/internal/pokeapi"
)

func cleanInput(text string) []string {
	toLowerCase := strings.ToLower(text)
	words := strings.Fields(toLowerCase)

	return words
}

type config struct {
	commands         map[string]cliCommand
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	pokedex          map[string]pokeapi.PokemonDetails
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	commands := cfg.commands

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			break // EOF or read error
		}

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		command, exists := commands[commandName]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		if err := command.callback(cfg, words[1:]...); err != nil {
			fmt.Println(err)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error reading input:", err)
	}
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    help,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore <location_name>",
			description: "Explore a location",
			callback:    explore,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Attempt to catch a pokemon",
			callback:    catch,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "Gets information about a pokemon",
			callback:    inspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all the caught pokemon",
			callback:    pokedex,
		},
	}
}
