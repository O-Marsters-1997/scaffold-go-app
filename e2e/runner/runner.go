//go:build e2e

package runner

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/scaffold"
)

type Recorder struct {
	Log string
}

var _ scaffold.Runner = Recorder{}

func (r Recorder) Run(_ context.Context, _ string, argv ...string) error {
	f, err := os.OpenFile(r.Log, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open runner log: %w", err)
	}
	_, werr := fmt.Fprintln(f, strings.Join(argv, " "))
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	return werr
}
