package main

import (
	"os"
	"fmt"
	"bufio"
	"strings"
)

type cliCommand struct {
	name		string
	description	string
	callback	func() error
}

func mapCommands() map[string]cliCommand {
	mappedCmnds := map[string]cliCommand {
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
	return strings.Fields(text)
}

func startRepl() {
	mappedCmnds := mapCommands()
	scnr := bufio.NewScanner(os.Stdin)
	for true {
		fmt.Print("Pokedex > ")
		scnr.Scan()
		cmnd := cleanInput(scnr.Text())[0]
		err := mappedCmnds[cmnd].callback()
		if err != nil {
			fmt.Println("Unknown command")
		}
	}
}