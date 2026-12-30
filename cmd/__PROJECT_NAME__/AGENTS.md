# AGENTS.md - __PROJECT_NAME__ Module Guide

Module-specific guidelines for the __PROJECT_NAME__ CLI module.

**Parent**: See `cmd/AGENTS_COMMON.md` for common rules.

______________________________________________________________________

## Module Overview

**Purpose**: Main CLI entry point for gz-__PROJECT_NAME__
**Binary**: `gz-__PROJECT_NAME__`
**Entry Point**: `main.go`

______________________________________________________________________

## Command Structure

### Root Command (`root.go`)

- Defines the root Cobra command
- Constructs a fresh command tree in `newRootCommand()`
- Registers global diagnostics with `cli.AddGlobalV2Flags`
- Declares text help and Cobra completion, then validates the tree before dispatch

### Adding New Commands

1. Create `{command}.go` file

1. Construct the command and declare its output policy together:

   ```go
   func newStatusCommand() *cobra.Command {
       var flags cli.OutputV2Flags
       cmd := &cobra.Command{
           Use:   "status",
           Short: "Show status",
           Args:  cobra.NoArgs,
           RunE: func(cmd *cobra.Command, _ []string) error {
               options, err := flags.Resolve()
               if err != nil {
                   return err
               }
               return cli.NewOutput().SetWriter(cmd.OutOrStdout()).SetOptions(options).Print("ready")
           },
       }
       cli.AddOutputV2Flags(cmd, &flags)
       return cmd
   }
   ```

1. Register it in `newRootCommand()` before `cli.DeclareCobraBuiltins(root)`:

   ```go
   root.AddCommand(newStatusCommand())
   ```

______________________________________________________________________

## Key Patterns

### Flag Handling

Use `cli.DeclareTextOutput(cmd)` for text-only commands. Declare each command,
including hidden commands and command groups. Aliases share their command's
policy. Give file destinations distinct names such as `--output-file`. Keep
global diagnostics on the root and reject invalid options before side effects.

### Error Handling

- Use `RunE` instead of `Run` for commands that can fail
- Return errors, don't `os.Exit()` directly
- Let root command handle exit codes

### Output

- Use `cmd.OutOrStdout()` for the result and `cmd.ErrOrStderr()` for diagnostics.
- Select a supported format and layout through the shared output API. See the
  [quick start](../../docs/10-getting-started/11-quick-start.md) for examples.
- Preserve arguments after `--` when delegating to another program.

______________________________________________________________________

## Testing

The [output tests](output_test.go) walk the actual command tree and exercise
the CLI in a separate process. Extend them for new output formats and commands.
The `github-test` profile and `make test` explicitly include this command package
because Go skips directories beginning with an underscore in `./...`. Use the
declared DVA profiles for development checks.

______________________________________________________________________

## Dependencies

- `github.com/spf13/cobra` - CLI framework
- `github.com/gizzahub/gzh-cli-core/cli` - output and diagnostics
- Internal packages from `internal/`
- Public APIs from `pkg/`

______________________________________________________________________

**Last Updated**: 2024-12-05
