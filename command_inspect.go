package main

import (
	"fmt"

	"github.com/hamstersnore/golang-pokedex/models"
)

func commandInspect(c *config, name string) error {
	pokemon, ok := c.pokedex[name]
	if !ok {
		return fmt.Errorf("Unknown Pokemon or not caught")
	}
	printPokemonStats(pokemon)
	return nil
}

func printPokemonStats(pokemon models.Pokemon) {
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for i := range pokemon.Stats {
		s := pokemon.Stats[i]
		fmt.Printf("- %s: %d\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Println("Types:")
	for i := range pokemon.Types {
		fmt.Printf("- %s\n", pokemon.Types[i].Type.Name)
	}
}
