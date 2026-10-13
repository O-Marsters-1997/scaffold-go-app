package commands

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/scaffold"
)

func newCommand(embeddedRef string) *cli.Command {
	return &cli.Command{
		Name:      "new",
		Usage:     "scaffold a new project from a preset",
		ArgsUsage: "<name>",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "preset", Usage: "preset to apply", Required: true},
			&cli.StringSliceFlag{Name: "set", Usage: "answer a question as `KEY=VALUE`"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() != 1 {
				return errors.New("new takes exactly one <name>")
			}
			name := cmd.Args().First()
			abs, err := filepath.Abs(name)
			if err != nil {
				return fmt.Errorf("resolve %s: %w", name, err)
			}
			answers, err := parseSets(cmd.StringSlice("set"))
			if err != nil {
				return err
			}
			c, err := openCatalog(cmd.Root().String(catalogFlag), embeddedRef)
			if err != nil {
				return err
			}
			preset, ok := c.Presets[cmd.String("preset")]
			if !ok {
				return fmt.Errorf("%w: %s", catalog.ErrUnknownPreset, cmd.String("preset"))
			}
			s := scaffold.Scaffolder{Catalog: c, Runner: runner}
			_, err = s.New(ctx, scaffold.Request{
				Dir:     name,
				Name:    filepath.Base(abs),
				Layers:  preset.Layers,
				Answers: answers,
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.Root().Writer, "created %s\n", name)
			return nil
		},
	}
}

func parseSets(sets []string) (map[string]string, error) {
	out := map[string]string{}
	for _, kv := range sets {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("--set %q: want KEY=VALUE", kv)
		}
		out[k] = v
	}
	return out, nil
}
