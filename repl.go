package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/hamstersnore/golang-pokedex/models"
	"github.com/hamstersnore/golang-pokedex/pokecache"
)

type config struct {
	commandRegistry  map[string]cliCommand
	nextLocation     string
	previousLocation string
	client           *http.Client
	cache            *pokecache.Cache
	pokedex          map[string]models.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

func cleanInput(text string) []string {
	trimmed := strings.Trim(text, " ")
	replaced := strings.ReplaceAll(trimmed, "  ", " ")
	lowered := strings.ToLower(replaced)
	splitted := strings.Split(lowered, " ")
	return splitted
}

func startRepl(c *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for true {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		splitInput := cleanInput(input)
		firstWord := splitInput[0]
		parameter := ""
		if len(splitInput) > 1 {
			parameter = splitInput[1]
		}
		command, ok := c.commandRegistry[firstWord]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := command.callback(c, parameter)
		if err != nil {
			fmt.Printf("Error: %s\n", err.Error())
		}
	}
}
