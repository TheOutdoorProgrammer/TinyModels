package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/TheOutdoorProgrammer/TinyModels/models/counts"
	"github.com/TheOutdoorProgrammer/TinyModels/tinymodel"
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
					switch tinymodel.ModelName(c.String("model")) {
					case counts.ModelName:
						return counts.Train()
					default:
						return fmt.Errorf("Unknown model %s", c.String("model"))
					}

				},
			},
			{
				Name: "run",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "model",
						Required: true,
					},
				},
				Arguments: []cli.Argument{
					&cli.StringArgs{
						Name: "prompt",
						Min:  1,
						Max:  -1,
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					switch tinymodel.ModelName(c.String("model")) {
					case counts.ModelName:
						r, err := counts.Run(c.StringArgs("prompt")...)
						if err != nil {
							return err
						}
						fmt.Println(r)
					default:
						return fmt.Errorf("Unknown model %s", c.String("model"))
					}
					return nil
				},
			},
		},
	}

	err := cmd.Run(context.Background(), os.Args)
	if err != nil {
		log.Fatal(err)
	}
}
