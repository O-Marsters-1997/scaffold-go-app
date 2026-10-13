package commands

import "github.com/urfave/cli/v3"

func Router(embeddedRef string) []*cli.Command {
	return []*cli.Command{
		listCommand(embeddedRef),
		newCommand(embeddedRef),
	}
}
