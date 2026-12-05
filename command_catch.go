package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func checkIfCaught(baseExperience int) bool {
	const threshold int = 40
	if baseExperience <= threshold {
		return true
	} else {
		return rand.Intn(baseExperience) <= threshold
	}
}

func catch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	pokemonName := args[0]

	pokemonDetails, err := cfg.pokeapiClient.GetPokemonDetails(pokemonName)

	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	if checkIfCaught(pokemonDetails.BaseExperience) {
		fmt.Printf("%s was caught!\n", pokemonName)
		fmt.Println("You may now inspect it with the inspect command.")
		cfg.pokedex[pokemonName] = pokemonDetails
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}
