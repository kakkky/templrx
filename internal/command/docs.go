package command

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/kakkky/templrx/internal/docs"
)

func docsCommand() *cli.Command {
	return &cli.Command{
		Name:  "docs",
		Usage: "read the built-in documentation",
		Description: `The same guides as internal/docs/topics in the repository, embedded in the
binary so they always match this version of templrx.`,
		Commands: []*cli.Command{
			{
				Name:  "list",
				Usage: "print the topics as JSON (name, description)",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					topics, err := docs.List()
					if err != nil {
						return err
					}
					enc := json.NewEncoder(cmd.Root().Writer)
					enc.SetIndent("", "  ")
					return enc.Encode(topics)
				},
			},
			{
				Name:      "show",
				Usage:     "print one topic as Markdown",
				ArgsUsage: "<topic>",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() != 1 {
						return fmt.Errorf("usage: templrx docs show <topic> (run `templrx docs list` for the topics)")
					}
					t, err := docs.Show(cmd.Args().First())
					if err != nil {
						return err
					}
					_, err = fmt.Fprint(cmd.Root().Writer, t.Body())
					return err
				},
			},
		},
	}
}
