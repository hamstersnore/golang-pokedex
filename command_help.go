package main

import "fmt"

func commandHelp(c *config, parameter string) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	for _, value := range c.commandRegistry {
		fmt.Printf("%s: %s\n", value.name, value.description)
	}
	return nil
}
