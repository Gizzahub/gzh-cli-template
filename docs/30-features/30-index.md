# Features

## Feature Index

| Feature                            | Description        | Status    |
| ---------------------------------- | ------------------ | --------- |
| [Core Feature](31-core-feature.md) | Main functionality | ✅ Stable |
| Version Info                       | Display version    | ✅ Stable |

## Adding New Features

1. Create command in `cmd/__PROJECT_NAME__/`
1. Implement logic in `internal/`
1. Add tests
1. Document in `docs/30-features/`

## Command Template

Use the [command registration example](../../cmd/__PROJECT_NAME__/AGENTS.md#adding-new-commands)
and the [output contract tests](../../cmd/__PROJECT_NAME__/output_test.go).

## See Also

- [Architecture](../20-architecture/20-overview.md)
- [Configuration](../40-configuration/40-overview.md)
