package main

import (
	"fmt"
	"bufio"
	"os"
	"strings"
)

type config struct {
	commands map[string]cliCommand
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		command, ok := cfg.commands[words[0]]
		if ok == false {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback(cfg)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)
	return strings.Fields(lowered)	
}

type cliCommand struct {
	name			string
	description		string
	callback		func(*config) error 	
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:			"exit",
			description:	"Exit the Pokedex",
			callback:		commandExit,
		},
		"help": {
			name:			"help",
			description:	"Display a help message",
			callback:		commandHelp,
		},
	}
}