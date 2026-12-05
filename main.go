package main

import (
	"time"

	"github.com/ManuelTavera/pokedexcli/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{
		commands:      getCommands(),
		pokeapiClient: pokeClient,
		pokedex:       make(map[string]pokeapi.PokemonDetails),
	}
	startRepl(cfg)
}
