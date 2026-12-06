package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/danielcopaciu/go-vpn/cmd"
	"github.com/urfave/cli/v3"
)

func main() {
	app := &cli.Command{
		Name:  "go-vpn",
		Usage: "A simple VPN application",
		Commands: []*cli.Command{
			cmd.ClientCommand,
			cmd.ServerCommand,
		},
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		slog.Error("error while running app","error", err.Error())
		os.Exit(2)
	}
}


