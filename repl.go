package main

import (
	"strings"
	"os"
	"fmt"
)

type cliCommand struct {
	name	string
	description	string
	callback func() error
}

// var commandMap = map[string]cliCommand{
// 	"exit": {
// 		name:        "exit",
// 		description: "Exit the Pokedex",
// 		callback:    commandExit,
// 	},
// 	"help": {
// 		name:			"help",
// 		description:	"Displays a help message",
// 		callback:	commandHelp,	
// 	},
// }
// Instead of var commandMap = ...
func getCommands() map[string]cliCommand {
    return map[string]cliCommand{
        "help": {
            name:        "help",
            description: "Displays a help message",
            callback:    commandHelp,
        },
        "exit": {
            name:        "exit",
            description: "Exit the Pokedex",
            callback:    commandExit,
        },
    }
}


func cleanInput(text string) []string{
	cleanedText := strings.Fields(strings.ToLower(text))
	return cleanedText
}

func commandExit() error {
	fmt.Printf("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}
