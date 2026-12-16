package main

import (
	"context"
	"os"

	"github.com/TheOutdoorProgrammer/TinyModels/tinymodel"
	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:   "test",
		Usage:  "this is just a test",
		Action: tinymodel.Run,
	}

	cmd.Run(context.Background(), os.Args)
}
