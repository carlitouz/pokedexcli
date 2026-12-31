package main

import "fmt"

func commandMap(*config) error {
	fmt.Println("Displaying the next 20 locations")
	return nil
}

func commandMapBack(*config) error {
	fmt.Println("Displaying the previous 20 locations")
	return nil
}
