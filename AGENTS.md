# AGENTS.md

## Project

`rcopy` backs up the default branch of personal Git repositories to mirrors on
GitHub, GitLab, and Bitbucket Cloud. Sync runs in one direction from source to mirrors.
See `go.mod` for the Go version and dependencies.

## Investigating a command

1. Check [CLI commands](docs/cli.md) and run `./bin/run.sh --help` for the command summary.
2. Start at `cmd/rcopy/main.go` for dispatch and help. Follow the command into
   its matching file in `cmd/rcopy/` for flags, validation, and orchestration.
3. Read the adjacent `*_test.go` files and follow calls into the relevant package.

| Package | Where to look |
| --- | --- |
| `internal/workspace` | Workspace layout in `workspace.go`, YAML configuration in `config.go` |
| `internal/mirror` | Sync planning in `plan.go`, execution in `sync.go` |
| `internal/git` | Local Git commands and remote operations |
| `internal/provider` | Provider APIs, token checks in `auth_*.go`, permissions in `permissions.go` |
| `internal/keychain` | Credential storage in the OS keychain |

## CLI errors

Follow the [exit status rules](docs/cli.md#exit-status-and-errors). Return errors
to `main` so it prints them to stderr and exits with a nonzero status. Identify
the failed operation and relevant provider, file, or argument. Include the cause
and a corrective action when known. Never print credentials.

When adding or changing a failure path, test the exit status and stderr message.
Use `checkCommandFailure` in `cmd/rcopy/exit_test.go` for failures with empty stdout.

## Development and verification

Run commands from the repository root. The scripts in `bin/` default to a
temporary Go build cache when `GOCACHE` is unset.

| Task | Command |
| --- | --- |
| Download dependencies | `go mod download` |
| Build the local `./rcopy` binary | `make build` |
| Run a focused test group | `go test ./cmd/rcopy -run '^TestSync' -count=1` |
| Run a package's tests | `go test ./internal/mirror -count=1` |
| Run all tests uncached | `make test` |
| Build and run all tests | `make check` |

Keep tests beside the code they cover. For a bug fix, reproduce the failure
with a regression test first. Run focused tests while iterating and `make check`
after code changes.

- For CLI tests, use temporary workspaces as in `cmd/rcopy/sync_test.go`.
- For provider tests, stub HTTP requests as in `internal/provider/github_test.go`.
- For sync tests, use local Git repositories as in `internal/mirror/sync_test.go`.

## Documentation

For user-visible changes, update the affected examples and descriptions.
Start with the [documentation index](docs/index.md).

- Commands and flags — keep built-in help and [CLI commands](docs/cli.md) aligned.
- Installation and common workflows — [README](README.md).
- Credentials — [keychain](docs/keychain.md), [authentication](docs/authentication.md), and [permissions](docs/permissions.md).
- Configuration and sync — [workspace](docs/workspace.md), [sync](docs/sync.md), and [mirrors](docs/mirrors.md).

## Credentials and remote repositories

- Never commit `.secret` or `.config`. Both are git-ignored and contain local credentials or configuration.
- Keep routine tests isolated from real keychain entries and hosted repositories.
- Use `sync --dry-run` from a workspace root with `--provider` to preview a plan
  offline. It cannot verify remote permissions or Git history.
