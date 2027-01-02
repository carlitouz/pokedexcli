package main

import (
	"time"

	"github.com/carlitouz/pokedexcli/internal/pokeapi"
	"github.com/carlitouz/pokedexcli/internal/pokemon"
)

func main() {
	pokeClient := pokeapi.NewClient(time.Second*5, time.Minute*5)
	cfg := &config{
		commands:      getCommands(),
		pokeapiClient: pokeClient,
		pokedex:       map[string]pokemon.Pokemon{},
	}
	startRepl(cfg)
}
