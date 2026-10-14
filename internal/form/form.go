package form

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/scaffold"
)

const customChoice = "\x00custom"

type Form struct {
	Accessible bool
}

var _ scaffold.Asker = (*Form)(nil)

func (f *Form) AskAbout(ctx context.Context) (string, error) {
	var about string
	input := huh.NewInput().Title("What is this project?").Value(&about).Validate(func(v string) error {
		if strings.TrimSpace(v) == "" {
			return errors.New("describe what the project is for")
		}
		return nil
	})
	if err := f.run(ctx, input); err != nil {
		return "", err
	}
	return strings.TrimSpace(about), nil
}

func (f *Form) ChooseLayers(ctx context.Context, c *catalog.Catalog) ([]string, error) {
	var from string
	opts := []huh.Option[string]{}
	for _, name := range slices.Sorted(maps.Keys(c.Presets)) {
		label := name
		if d := c.Presets[name].Description; d != "" {
			label = name + " - " + d
		}
		opts = append(opts, huh.NewOption(label, name))
	}
	opts = append(opts, huh.NewOption("pick individual layers", customChoice))

	if err := f.run(ctx, huh.NewSelect[string]().Title("Start from").Options(opts...).Value(&from)); err != nil {
		return nil, err
	}
	if from != customChoice {
		return slices.Clone(c.Presets[from].Layers), nil
	}

	var picked []string
	layerOpts := make([]huh.Option[string], 0, len(c.Layers))
	for _, name := range slices.Sorted(maps.Keys(c.Layers)) {
		layerOpts = append(layerOpts, huh.NewOption(name, name))
	}
	if err := f.run(ctx, huh.NewMultiSelect[string]().Title("Layers").Options(layerOpts...).Value(&picked).Validate(func(v []string) error {
		if len(v) == 0 {
			return errors.New("pick at least one layer")
		}
		return nil
	})); err != nil {
		return nil, err
	}
	return picked, nil
}

func (f *Form) Ask(ctx context.Context, layer string, qs []catalog.Question) (map[string]string, error) {
	values := make([]string, len(qs))
	bools := make([]bool, len(qs))
	fields := make([]huh.Field, len(qs))
	for i, q := range qs {
		title := q.Prompt
		if title == "" {
			title = q.Name
		}
		title = layer + ": " + title
		switch q.Kind {
		case catalog.KindBool:
			bools[i], _ = strconv.ParseBool(q.Default)
			fields[i] = huh.NewConfirm().Title(title).Value(&bools[i])
		case catalog.KindChoice:
			values[i] = q.Default
			if values[i] == "" {
				values[i] = q.Choices[0]
			}
			opts := make([]huh.Option[string], len(q.Choices))
			for j, c := range q.Choices {
				opts[j] = huh.NewOption(c, c)
			}
			fields[i] = huh.NewSelect[string]().Title(title).Options(opts...).Value(&values[i])
		default:
			values[i] = q.Default
			fields[i] = huh.NewInput().Title(title).Value(&values[i])
		}
	}
	if err := f.run(ctx, fields...); err != nil {
		return nil, err
	}

	out := make(map[string]string, len(qs))
	for i, q := range qs {
		if q.Kind == catalog.KindBool {
			out[q.Name] = strconv.FormatBool(bools[i])
			continue
		}
		out[q.Name] = values[i]
	}
	return out, nil
}

func (f *Form) run(ctx context.Context, fields ...huh.Field) error {
	err := huh.NewForm(huh.NewGroup(fields...)).WithAccessible(f.Accessible).RunWithContext(ctx)
	if err != nil {
		return fmt.Errorf("run form: %w", err)
	}
	return nil
}
