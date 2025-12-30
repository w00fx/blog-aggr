package main

import "fmt"

type command struct {
	Name string
	Args []string
}

type commands struct {
	registeredCommands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	if v, ok := c.registeredCommands[cmd.Name]; ok {
		return v(s, cmd)
	} else {
		return fmt.Errorf("command don't exist")
	}
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.registeredCommands[name] = f
}
