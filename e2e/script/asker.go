//go:build e2e

package script

import (
	"context"
	"errors"
	"strings"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/scaffold"
)

type Asker struct {
	Script string
}

var _ scaffold.Asker = Asker{}

func (a Asker) AskAbout(_ context.Context) (string, error) {
	v, ok := a.lines()["about"]
	if !ok {
		return "", errors.New("script has no about line")
	}
	return v, nil
}

func (a Asker) ChooseLayers(_ context.Context, _ *catalog.Catalog) ([]string, error) {
	v, ok := a.lines()["layers"]
	if !ok {
		return nil, errors.New("script has no layers line")
	}
	return strings.Split(v, ","), nil
}

func (a Asker) Ask(_ context.Context, _ string, qs []catalog.Question) (map[string]string, error) {
	lines := a.lines()
	out := map[string]string{}
	for _, q := range qs {
		if v, ok := lines[q.Name]; ok {
			out[q.Name] = v
		}
	}
	return out, nil
}

func (a Asker) lines() map[string]string {
	out := map[string]string{}
	for _, line := range strings.FieldsFunc(a.Script, func(r rune) bool { return r == '\n' || r == ';' }) {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			out[k] = v
		}
	}
	return out
}
