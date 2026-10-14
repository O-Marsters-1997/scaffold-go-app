package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mattn/go-isatty"
	"github.com/urfave/cli/v3"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/form"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/scaffold"
)

func newCommand(embeddedRef string) *cli.Command {
	return &cli.Command{
		Name:      "new",
		Usage:     "scaffold a new project from a preset and/or layers",
		ArgsUsage: "<name>",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "about", Usage: "what the project is for, recorded in CONTEXT.md"},
			&cli.StringFlag{Name: "preset", Usage: "preset to apply"},
			&cli.StringSliceFlag{Name: "layer", Usage: "add a layer, repeatable"},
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
			layers, err := selectLayers(c, cmd.String("preset"), cmd.StringSlice("layer"))
			if err != nil {
				return err
			}
			about := cmd.String("about")
			if strings.TrimSpace(about) == "" {
				if a := formAsker(); a != nil {
					if about, err = a.AskAbout(ctx); err != nil {
						return err
					}
				}
			}
			s := scaffold.Scaffolder{Catalog: c, Runner: runner}
			if len(layers) == 0 {
				s.Asker = formAsker()
			}
			_, err = s.New(ctx, scaffold.Request{
				Dir:     name,
				Name:    filepath.Base(abs),
				About:   about,
				Layers:  layers,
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

func formAsker() scaffold.Asker {
	if asker != nil {
		return asker
	}
	if isTTY(os.Stdin) && isTTY(os.Stdout) {
		return &form.Form{}
	}
	return nil
}

func isTTY(f *os.File) bool {
	return isatty.IsTerminal(f.Fd())
}

func selectLayers(c *catalog.Catalog, presetName string, extra []string) ([]string, error) {
	var layers []string
	if presetName != "" {
		preset, ok := c.Presets[presetName]
		if !ok {
			return nil, fmt.Errorf("%w: %s", catalog.ErrUnknownPreset, presetName)
		}
		layers = append(layers, preset.Layers...)
	}
	return append(layers, extra...), nil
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
