package main

import (
	"errors"
	"fmt"
)

func inspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	pokemonName := args[0]

	_, err := cfg.pokeapiClient.GetPokemonDetails(pokemonName)

	if err != nil {
		return err
	}

	if details, ok := cfg.pokedex[pokemonName]; ok {
		fmt.Printf("Name: %s\n", details.Name)
		fmt.Printf("Height: %d\n", details.Height)
		fmt.Printf("Weight: %d\n", details.Weight)
		for _, stats := range details.Stats {
			fmt.Printf("-%v: %v\n", stats.Stat.Name, stats.BaseStat)
		}
		for _, types := range details.Types {
			fmt.Printf("- %s\n", types.Type.Name)
		}
	} else {
		fmt.Println("You have not caught that pokemon")
	}

	return nil
}
