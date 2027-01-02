package main

import (
	"errors"
	"fmt"

	"github.com/carlitouz/pokedexcli/internal/pokeapi"
)

func commandMap(cfg *config, args ...string) error {
	locsResp, err := cfg.pokeapiClient.ListLocations(cfg.nextUrl)
	if err != nil {
		return err
	}

	cfg.nextUrl = locsResp.Next
	cfg.previousUrl = locsResp.Previous

	printLocations(locsResp)

	return nil
}

func commandMapBack(cfg *config, args ...string) error {
	if cfg.previousUrl == nil {
		return errors.New("you're on the first page")
	}

	locsResp, err := cfg.pokeapiClient.ListLocations(cfg.previousUrl)
	if err != nil {
		return err
	}

	cfg.nextUrl = locsResp.Next
	cfg.previousUrl = locsResp.Previous

	printLocations(locsResp)

	return nil
}

func printLocations(location pokeapi.LocationAreas) {
	if len(location.Results) <= 0 {
		fmt.Println("no results")
		return
	}
	for _, loc := range location.Results {
		fmt.Println(loc.Name)
	}
}
