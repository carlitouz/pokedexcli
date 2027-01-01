package main

import (
	"fmt"

	"github.com/carlitouz/pokedexcli/fetchfromapi"
)

func commandMap(cfg *config) error {
	if cfg.next == "" {
		return fmt.Errorf("you're on the last page")
	}
	if cfg.next == "not started" {
		cfg.next = fetchfromapi.UrlLocationAreas
	}

	locations, err := fetchfromapi.GetLocationAreas(cfg.next)
	if err != nil {
		return fmt.Errorf("could not load location areas. error: %w", err)
	}

	if locations.Next != nil {
		cfg.next = *locations.Next
	} else {
		cfg.next = ""
	}
	if locations.Previous != nil {
		cfg.previous = *locations.Previous
	} else {
		cfg.previous = ""
	}

	printLocations(locations)

	return nil
}

func commandMapBack(cfg *config) error {
	if cfg.previous == "" {
		return fmt.Errorf("you're on the first page")
	}

	locations, err := fetchfromapi.GetLocationAreas(cfg.previous)
	if err != nil {
		return fmt.Errorf("could not load location areas. Error: %w", err)
	}

	if locations.Next != nil {
		cfg.next = *locations.Next
	} else {
		cfg.next = ""
	}
	if locations.Previous != nil {
		cfg.previous = *locations.Previous
	} else {
		cfg.previous = ""
	}

	printLocations(locations)

	return nil
}

func printLocations(location fetchfromapi.LocationAreas) {
	if len(location.Results) <= 0 {
		fmt.Println("no results")
		return
	}
	for _, loc := range location.Results {
		fmt.Println(loc["name"])

		/* 	USING THESE TO CHECK IDS OF LOCS
		ON LINES FOR EASIER DEBUGGING

		split := strings.Split(loc["url"], "/")
		fmt.Print(split[len(split)-2 : len(split)-1])

		*/
	}
}
