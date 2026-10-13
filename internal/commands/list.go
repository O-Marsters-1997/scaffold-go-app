package commands

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/urfave/cli/v3"

	scaff "github.com/O-Marsters-1997/scaffold-go-app"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
)

const catalogFlag = "catalog"

func listCommand(embeddedRef string) *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "list layers and presets",
		Action: func(_ context.Context, cmd *cli.Command) error {
			c, err := openCatalog(cmd.Root().String(catalogFlag), embeddedRef)
			if err != nil {
				return err
			}
			printCatalog(cmd.Root().Writer, c)
			return nil
		},
	}
}

func openCatalog(dir, embeddedRef string) (*catalog.Catalog, error) {
	if dir == "" {
		sub, err := fs.Sub(scaff.Catalog, "catalog")
		if err != nil {
			return nil, fmt.Errorf("open embedded catalog: %w", err)
		}
		c, err := catalog.Load(sub, embeddedRef)
		if err != nil {
			return nil, fmt.Errorf("load embedded catalog: %w", err)
		}
		return c, nil
	}

	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("open catalog: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("open catalog: %s is not a directory", dir)
	}
	c, err := catalog.Load(os.DirFS(dir), dirRef(dir))
	if err != nil {
		return nil, fmt.Errorf("load catalog %s: %w", dir, err)
	}
	return c, nil
}

func dirRef(dir string) string {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		return "local"
	}
	return strings.TrimSpace(string(out))
}

func printCatalog(w io.Writer, c *catalog.Catalog) {
	fmt.Fprintln(w, "layers:")
	for _, name := range slices.Sorted(maps.Keys(c.Layers)) {
		l := c.Layers[name]
		if len(l.Requires) == 0 {
			fmt.Fprintf(w, "  %s\n", name)
			continue
		}
		fmt.Fprintf(w, "  %s (requires: %s)\n", name, strings.Join(l.Requires, ", "))
	}
	fmt.Fprintln(w, "presets:")
	for _, name := range slices.Sorted(maps.Keys(c.Presets)) {
		p := c.Presets[name]
		fmt.Fprintf(w, "  %s: %s (layers: %s)\n", name, p.Description, strings.Join(p.Layers, ", "))
	}
}
