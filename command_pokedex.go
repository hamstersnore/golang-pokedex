package main

import (
	"fmt"

	"github.com/hamstersnore/golang-pokedex/models"
)

func commandPokedex(c *config, parameter string) error {
	if len(c.pokedex) == 0 {
		fmt.Println("No Pokemon in the pokedex")
	} else {
		printPokedex(c.pokedex)
	}
	return nil
}

func printPokedex(pokedex map[string]models.Pokemon) {
	fmt.Println("Your Pokedex:")
	for i := range pokedex {
		fmt.Printf("- %s", pokedex[i].Name)
	}
}
