# AGENTS.md

## Project
`rcopy` is a command line tool for synchronizing Git repositories between GitHub, GitLab, and Bitbucket.
Stack: Go 1.27.5 module; YAML configuration via `gopkg.in/yaml.v2`.

## Commands
- Setup: `go mod download`
- Build: `go build ./...`
- Run: `go run ./cmd/rcopy --help` (provider credentials come from the OS keychain)
- Tests: `go test ./... -count=1`
- **Full verification: `make check`**

## Validation
- **Full verification: `make check`** runs the build and test commands.
- Run `go test ./... -count=1` for test changes, or `go build ./...` for build changes.

## Hard constraints
- MUST NOT commit `.secret` or `.config`; they contain local credentials and configuration and are git-ignored.

