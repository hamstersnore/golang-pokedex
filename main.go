package main

import (
	"net/http"
	"time"

	"github.com/hamstersnore/golang-pokedex/models"
	"github.com/hamstersnore/golang-pokedex/pokecache"
)

func main() {
	c := config{
		commandRegistry: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Displays locations",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Displays previous locations",
				callback:    commandMapb,
			},
			"explore": {
				name:        "explore",
				description: "Explores map area",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Tries to catch a pokemon",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "Inspect Pokemon data",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "Shows Pokedex list",
				callback:    commandPokedex,
			},
		},
		nextLocation:     "",
		previousLocation: "",
		client: &http.Client{
			Timeout: 5 * time.Duration(5*time.Second),
		},
		cache:   pokecache.NewCache(5 * time.Minute),
		pokedex: make(map[string]models.Pokemon),
	}

	startRepl(&c)
}
