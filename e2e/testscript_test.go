//go:build e2e

package e2e_test

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

var (
	scaffBinDir string
	pkgDir      string
	update      = flag.Bool("update", false, "rewrite golden trees")
)

func TestMain(m *testing.M) {
	flag.Parse()
	wd, err := os.Getwd()
	if err != nil {
		panic("get working directory: " + err.Error())
	}
	pkgDir = wd

	dir, err := os.MkdirTemp("", "scaff-e2e-bin-*")
	if err != nil {
		panic("create scaff bin dir: " + err.Error())
	}

	build := exec.Command("go", "build", "-tags=e2e", "-o", filepath.Join(dir, "scaff"), "./cmd/scaff")
	build.Dir = ".."
	build.Stderr = os.Stderr
	build.Stdout = os.Stderr
	if err := build.Run(); err != nil {
		os.RemoveAll(dir)
		panic("build scaff -tags=e2e: " + err.Error())
	}
	scaffBinDir = dir

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestScripts(t *testing.T) {
	testscript.Run(t, testscript.Params{
		Dir: "tests",
		Cmds: map[string]func(*testscript.TestScript, bool, []string){
			"agent-check": cmdAgentCheck,
			"tree-golden": cmdTreeGolden,
		},
		Setup: func(env *testscript.Env) error {
			env.Vars = append(env.Vars,
				"HOME="+env.WorkDir,
				"PATH="+scaffBinDir+string(os.PathListSeparator)+os.Getenv("PATH"),
			)
			return nil
		},
	})
}
