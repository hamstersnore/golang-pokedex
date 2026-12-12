package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type config struct {
	commandRegistry  map[string]cliCommand
	nextLocation     string
	previousLocation string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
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
		command, ok := c.commandRegistry[firstWord]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := command.callback(c)
		if err != nil {
			fmt.Printf("Error: %v", err)
			os.Exit(100)
		}
	}
}
