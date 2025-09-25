package main

import (
	"log"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	state, err := initState()
	if err != nil {
		log.Fatal(err)
	}
	defer state.innerDb.Close()

	commands := initCommands()

	cliArgs := os.Args
	if len(cliArgs) < 2 {
		log.Fatal("please provide a command name after the app name")
	}

	commandName := cliArgs[1]
	commandArgs := cliArgs[2:]
	commandToRun := command{
		Name: commandName,
		Args: commandArgs,
	}

	err = commands.run(state, commandToRun)
	if err != nil {
		log.Fatal(err)
	}
}
