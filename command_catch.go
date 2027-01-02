package main

import (
	"fmt"
	"math/rand/v2"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: catch 'pokemon name'")
	}

	pokemonName := args[0]
	pokemonData, err := cfg.pokeapiClient.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	difficulty := 35.0 // could possibly increase with player level in the future
	catchChance := difficulty / float64(pokemonData.BaseExperience)
	rng := rand.Float64()
	isCaught := rng < catchChance

	fmt.Printf("Throwing a Pokeball at %s...", pokemonName)
	if isCaught {
		fmt.Printf("%s was caught!\n", pokemonName)
		cfg.pokedex[pokemonData.Name] = pokemonData
		return nil

	}
	fmt.Printf("%s escaped!\n", pokemonName)

	return nil
}
