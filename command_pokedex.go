package main

import (
	"errors"
	"fmt"
)

func pokedex(cfg *config, args ...string) error {
	if len(cfg.pokedex) <= 0 {
		return errors.New("You have not caught any pokemon.")
	}

	fmt.Println("Your pokedex:")
	for key, _ := range cfg.pokedex {
		fmt.Printf(" - %s\n", key)
	}

	return nil
}
