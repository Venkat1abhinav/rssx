package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/Venkat1abhinav/rsx-feed/internal/config"
)

type state struct {
	*config.Config
}

func main() {
	// config := config.NewConfig()

	cfg, err := config.ReadConfig()
	writeExit(err)

	ste := &state{
		&cfg,
	}

	cmds := commands{
		functions: map[string]func(*state, command) error{},
	}

	cmds.register("login", handlerLogin)

	if len(os.Args) < 2 {
		slog.Error("pass command line argument to users")
		os.Exit(1)
	}

	cmd := command{
		name: os.Args[1],
		args: os.Args[2:],
	}

	err = cmds.run(ste, cmd)

	writeExit(err)

	// err = cfg.SetUser("jane")
	// writeExit(cfg, err)

	// err = config.PrintFile()

	// writeExit(cfg, err)
}

func writeExit(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
