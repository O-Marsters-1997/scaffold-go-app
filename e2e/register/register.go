//go:build e2e

package register

import (
	"os"
	"path/filepath"

	"github.com/O-Marsters-1997/scaffold-go-app/e2e/runner"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/commands"
)

func init() {
	commands.RegisterRunner(runner.Recorder{Log: filepath.Join(os.Getenv("WORK"), "runner.log")})
}
