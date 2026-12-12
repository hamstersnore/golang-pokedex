package main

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
		},
		nextLocation:     "",
		previousLocation: "",
	}

	startRepl(&c)
}
