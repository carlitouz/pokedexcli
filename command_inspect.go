package main

import "fmt"

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("you must privde a pokemon name")
	}

	name := args[0]

	if _, exists := cfg.pokedex[name]; !exists {
		return fmt.Errorf("%v has not been caught", name)
	}

	fmt.Printf("Name: %v\n", cfg.pokedex[name].Name)
	fmt.Printf("Height: %v\n", cfg.pokedex[name].Height)
	fmt.Printf("Weight: %v\n", cfg.pokedex[name].Weight)
	fmt.Println("Stats:")

	for _, s := range cfg.pokedex[name].Stats {
		fmt.Printf(" -%s: %d\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range cfg.pokedex[name].Types {
		fmt.Printf(" -%s:\n", t.Type.Name)
	}

	return nil
}
