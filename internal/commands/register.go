package commands

import "github.com/O-Marsters-1997/scaffold-go-app/internal/scaffold"

var (
	runner scaffold.Runner = scaffold.ExecRunner{}
	asker  scaffold.Asker
)

func RegisterRunner(r scaffold.Runner) {
	runner = r
}

func RegisterAsker(a scaffold.Asker) {
	asker = a
}
