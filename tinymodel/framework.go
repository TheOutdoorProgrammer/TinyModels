package tinymodel

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func Run(ctx context.Context, cmd *cli.Command) error {
	fmt.Println("Test 123")
	return nil
}
