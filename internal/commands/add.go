package commands

import (
	"context"
	"errors"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/scaffold"
)

func addCommand(embeddedRef string) *cli.Command {
	return &cli.Command{
		Name:      "add",
		Usage:     "apply a layer to the project in the current directory",
		ArgsUsage: "<layer>",
		Flags: []cli.Flag{
			&cli.StringSliceFlag{Name: "set", Usage: "answer a question as `KEY=VALUE`"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() != 1 {
				return errors.New("add takes exactly one <layer>")
			}
			answers, err := parseSets(cmd.StringSlice("set"))
			if err != nil {
				return err
			}
			c, err := openCatalog(cmd.Root().String(catalogFlag), embeddedRef)
			if err != nil {
				return err
			}
			s := scaffold.Scaffolder{Catalog: c, Runner: runner}
			if _, err := s.Add(ctx, ".", cmd.Args().First(), answers); err != nil {
				return err
			}
			fmt.Fprintf(cmd.Root().Writer, "added %s\n", cmd.Args().First())
			return nil
		},
	}
}
