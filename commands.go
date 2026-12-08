package main

import "fmt"

type command struct {
	name string
	args []string
}

type commands struct {
	functions map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	function, ok := c.functions[cmd.name]

	if !ok {
		return fmt.Errorf("function does not exist!")
	}

	err := function(s, cmd)
	if err != nil {
		return err
	}

	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.functions[name] = f
}
