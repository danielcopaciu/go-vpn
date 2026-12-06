package cmd

import (
	"context"

	"github.com/urfave/cli/v3"
)

// ServerCommand represents the command to start the VPN server
var ServerCommand = &cli.Command{
	Name:   "server",
	Usage:  "Start the VPN server",
	Flags:  []cli.Flag{},
	Action: runServer(),
}

func runServer() func(ctx context.Context, cmd *cli.Command) error {
	return func(ctx context.Context, cmd *cli.Command) error {
		// Implement the logic to start the VPN server here
		return nil
	}
}
