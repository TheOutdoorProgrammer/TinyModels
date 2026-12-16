package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/TheOutdoorProgrammer/TinyModels/models/counts"
	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name: "TinyModels",
		Commands: []*cli.Command{
			{
				Name: "train",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "model",
						Required: true,
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					switch c.String("model") {
					case "counts":
						return counts.Train()
					default:
						return fmt.Errorf("Unknown model %s", c.String("model"))
					}

				},
			},
		},
	}

	err := cmd.Run(context.Background(), os.Args)
	if err != nil {
		log.Fatal(err)
	}
}
