package main

import (
	"fmt"
	"log/slog"
)

func handlerLogin(s *state, c command) error {
	if len(c.args) <= 0 {
		return fmt.Errorf("Arguments must be greater than 0")
	}

	username := c.args[0]

	err := s.SetUser(username)
	if err != nil {
		return err
	}

	slog.Info("Login is successfull!!")
	return nil
}
