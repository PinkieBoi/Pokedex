package main

import (
	"os"
	"fmt"
	"bufio"
	"strings"
)

type config struct {
	configState		string
	commandRegistry	map[string]cliCommand
}

type cliCommand struct {
	name		string
	description	string
	callback	func(cfg *config) error
}

func mapCommands(cfg *config) map[string]cliCommand {
	mappedCmnds := map[string]cliCommand{
		"exit": {
			name:			"exit",
			description:	"Exit the Pokedex",
			callback:		commandExit,
		},
		"help": {
			name:			"help",
			description:	"Displays a help message",
			callback:		commandHelp,
		},
	}
	return mappedCmnds
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func startRepl(cfg *config) {
	mappedCmnds := mapCommands(cfg)
	scnr := bufio.NewScanner(os.Stdin)
	for true {
		fmt.Print("Pokedex > ")
		scnr.Scan()
		cmnd := cleanInput(scnr.Text())[0]
		if len(cmnd) == 0 {
			continue
		}
		err := mappedCmnds[cmnd].callback(cfg)
		if err != nil {
			fmt.Println("Unknown command")
		}
	}
}