package main

import (
	"fmt"
)

type command struct {
	Name string
	Args []string
}

type commands struct {
	List map[string]func(*state, command) error
}

func initCommands() *commands {
	list := map[string]func(*state, command) error{}
	commands := commands{
		List: list,
	}
	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerUsers)
	commands.register("agg", handlerAgg)
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("feeds", handlerFeeds)
	commands.register("follow", middlewareLoggedIn(handlerFollow))
	commands.register("following", middlewareLoggedIn(handlerFollowing))
	commands.register("unfollow", middlewareLoggedIn(handlerUnfollow))

	return &commands
}

func (c *commands) run(s *state, cmd command) error {
	handler, found := c.List[cmd.Name]
	if !found {
		return fmt.Errorf("there is no command with name: %s", cmd.Name)
	}

	return handler(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.List[name] = f
}
