package main

import (
	"errors"
	"fmt"
)

func explore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a area name")
	}
	area := args[0]

	pokemonEncounters, err := cfg.pokeapiClient.ListPokemonEncounters(area)

	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", area)
	fmt.Println("Found Pokemon:")
	for _, pokemon := range pokemonEncounters {
		fmt.Printf(" - %s\n", pokemon.Pokemon.Name)
	}

	return nil
}
