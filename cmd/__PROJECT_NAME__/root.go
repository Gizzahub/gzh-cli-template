package main

import (
	"fmt"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/spf13/cobra"
)

// Execute runs the CLI and validates all registered output policies before dispatch.
func Execute() error {
	root := newRootCommand()
	if err := cli.ValidateOutputTree(root); err != nil {
		return fmt.Errorf("validate command output: %w", err)
	}
	return root.Execute()
}

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:          "gz-__PROJECT_NAME__",
		Short:        "A CLI tool built with gzh-cli template",
		SilenceUsage: true,
	}
	var global cli.GlobalFlags
	cli.AddGlobalV2Flags(root, &global)
	cli.DeclareTextOutput(root)
	root.AddCommand(newVersionCommand(), newHelloCommand())
	cli.DeclareCobraBuiltins(root)
	return root
}

func newVersionCommand() *cobra.Command {
	var output cli.OutputV2Flags
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Show version information",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			options, err := output.Resolve()
			if err != nil {
				return err
			}
			info := GetVersionInfo()
			if options.Format == "text" {
				_, err := fmt.Fprintf(cmd.OutOrStdout(), "Version:    %s\nGit Commit: %s\nBuild Date: %s\n",
					info.Version, info.GitCommit, info.BuildDate)
				return err
			}
			return cli.NewOutput().SetWriter(cmd.OutOrStdout()).SetOptions(options).Print(info)
		},
	}
	cli.AddOutputV2Flags(cmd, &output)
	return cmd
}

func newHelloCommand() *cobra.Command {
	var output cli.OutputV2Flags
	cmd := &cobra.Command{
		Use:   "hello [name]",
		Short: "Say hello",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			options, err := output.Resolve()
			if err != nil {
				return err
			}
			name := "World"
			if len(args) > 0 {
				name = args[0]
			}
			message := fmt.Sprintf("Hello, %s!", name)
			if options.Format == "text" {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), message)
				return err
			}
			return cli.NewOutput().SetWriter(cmd.OutOrStdout()).SetOptions(options).Print(map[string]string{"message": message})
		},
	}
	cli.AddOutputV2Flags(cmd, &output)
	return cmd
}
