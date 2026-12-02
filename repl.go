package main

import (
	"os"
	"fmt"
	"bufio"
	"strings"
)

func cleanInput(text string) []string {
	return strings.Fields(text)
}


func startRepl() {
	scnr := bufio.NewScanner(os.Stdin)
	for true {
		fmt.Print("Pokedex > ")
		scnr.Scan()
		cmnd := cleanInput(scnr.Text())[0]
		if cmnd == "exit" {
			return
		}
		fmt.Println("Your command was:", strings.ToLower(cmnd))
	}
}