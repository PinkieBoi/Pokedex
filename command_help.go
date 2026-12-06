package main

import (
	"fmt"
)

func commandHelp(cfg *config) error {
	fmt.Println("Usage:\n\nhelp: Displays a help message\nexit: Exit the Pokedex")
	return nil
}