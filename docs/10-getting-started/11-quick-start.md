# Quick Start

Get started with gz-__PROJECT_NAME__ in 5 minutes.

## Basic Usage

```bash
# Show help
gz-__PROJECT_NAME__ --help

# Greet a user
gz-__PROJECT_NAME__ hello World

# Show version
gz-__PROJECT_NAME__ version
```

## Common Commands

| Command                       | Description       |
| ----------------------------- | ----------------- |
| `gz-__PROJECT_NAME__ help`    | Show help         |
| `gz-__PROJECT_NAME__ version` | Show version info |
| `gz-__PROJECT_NAME__ hello`   | Greet a user      |

## CLI output

`hello` and `version` support text, JSON and YAML. Root help, `help` and shell
completion use their native text or shell formats. For these two result
commands, a summary preserves every field. There are no lists to truncate,
so `--max-rows` is unsupported.

```bash
# Full JSON with indentation
gz-__PROJECT_NAME__ version --json

# Full JSON on one line
gz-__PROJECT_NAME__ version -o json --compact

# Summary with indentation
gz-__PROJECT_NAME__ hello --json --summary

# Summary on one line
gz-__PROJECT_NAME__ hello --llm

# Write the result to a file using shell redirection
gz-__PROJECT_NAME__ version --json > version.json
```

Explicit options take precedence over `GZH_OUTPUT`, agent detection and the
text default, in that order. For example, `AI_AGENT=codex` selects the agent
default when `GZH_OUTPUT` is unset. Use
`--json` when you need the full document even in an agent session. The
`--json --llm` combination also selects full, indented JSON. A conflicting
selection or unknown format fails with exit 1 and a diagnostic on stderr.
Success returns exit 0. Use `-o` or `--output` for the format. A caller that
previously passed a filename to `-o` in a template example should redirect
stdout as shown above.

## Next Steps

- [Configuration Guide](12-first-configuration.md)
- [Feature Documentation](../30-features/30-index.md)
