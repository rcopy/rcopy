# rcopy

## Overview

Use `rcopy` to back up the default branch of personal and organization Git repositories
across GitHub, GitLab, and Bitbucket Cloud. Each [sync](docs/sync.md) copies
the branch and its commit history from the source to one or more mirrors.

Keep working in the source repository and treat the mirrors as read-only replicas.
`rcopy` syncs in one direction. It leaves access permissions to the hosting provider.

## Contents

- [Documentation index](docs/index.md)
- [Installation](#installation)
- [Setup](#setup)
- [Commands](#commands)
  - [`keychain`](#keychain)
  - [`auth`](#auth)
  - [`workspace init`](#workspace-init)
  - [`list`](#list)
  - [`sync`](#sync)
- [Development](#development)
- [License](#license)

## Installation

Run `make install` to install the CLI at `~/.local/bin/rcopy`.

## Setup

After [installation](#installation), set up a workspace to mirror GitHub repositories to GitLab.
Start with an empty `~/repositories` directory.

```sh
rcopy keychain set --provider github
rcopy keychain set --provider gitlab
rcopy auth login --provider gh
rcopy auth login --provider gl
mkdir -p ~/repositories
cd ~/repositories
rcopy workspace init
rcopy list --provider gh --output github/config.yaml
```

Edit `github/config.yaml`. Set `destinations: [gitlab]` for each repository you want
to mirror. Leave the others at `destinations: []`. Preview the changes, then confirm the sync.

```sh
rcopy sync --provider gh --dry-run
rcopy sync --provider gh
```

GitHub and GitLab store a token in the OS keychain. Bitbucket also stores a username
used as the workspace slug. See [Keychain](docs/keychain.md) for credential requirements.

## Commands

Run `rcopy --help` to print the command summary. Wherever `--provider` is accepted,
matching ignores case and accepts letters in order if they uniquely identify a provider.
For example, `GH`, `gl`, and `bb` work. `git` is ambiguous and returns an unknown provider error.

### `keychain`

```text
rcopy keychain <set|status|remove> --provider <github|gitlab|bitbucket>
```

`set` saves credentials, `status` reports which fields are set, and `remove` deletes credentials
for the selected provider. `set` prompts without echo when run in a terminal. See [Keychain](docs/keychain.md)
for the fields each provider needs.

### `auth`

```text
rcopy auth login --provider <github|gitlab|bitbucket>
```

Authenticates with the stored credentials and reports granted scopes when available,
token expiration, and repository list, read, write, and creation checks. Bitbucket
expiration is reported as `unavailable`. Expiration is informational.

For GitLab, `auth login` uses `active=true` to skip both archived projects and
projects scheduled for deletion when selecting a repository for permission checks.

`Token ready: YES` requires all four checks to pass. A successful login can still
report `Token ready: NO` and exit successfully if a permission is denied or cannot
be confirmed. The checks do not push changes, create repositories, or test SSH access.
See [repository permission checks](docs/permissions.md) for details.

### `workspace init`

```sh
mkdir -p ~/repositories
cd ~/repositories
rcopy workspace init
```

Start in an empty directory. The first run creates a `.rcopy-workspace` marker.
If the directory contains anything (including hidden files) and has no marker,
initialization exits with status 1 without changing the directory. For each provider
with all required fields in the OS keychain, it creates `<provider>/repos/`. Run it
again after adding credentials to create missing directories. Existing files and
repositories are preserved. No repositories are cloned or configuration files generated.

The root `.gitignore` excludes each provider’s `repos/` directory so you can track
the configuration files in Git. Reruns append missing rules without replacing your own.

See the [workspace workflow](docs/workspace.md) for the directory layout.

### `list`

```text
rcopy list [--provider <github|gitlab|bitbucket>] [--format <text|json>] [--default-target <provider>]... [--output <file>]
```

Use `--provider` to query one provider or omit it to query every provider with
complete OS keychain credentials. If the selected credentials are incomplete or
no providers are available, the command reports how to set credentials. Listing
works from any directory without a workspace or local configuration. Clone URLs
use HTTPS.

For GitLab, `list` includes projects where you are a member, including archived
projects. It skips any project whose [GitLab API response](https://docs.gitlab.com/api/projects/#list-all-projects)
contains a deletion date in `marked_for_deletion_on` or the deprecated
`marked_for_deletion_at`. This filter applies to text, JSON, and YAML output.

The default output is a table. `--format json` prints an array of objects with
`provider`, `name`, and `clone_url` fields. JSON and YAML include `owner` for
repositories outside the default account. The table shows these as `owner/name`.

```sh
rcopy list --provider gh --output github/config.yaml
```

`--output` also writes a new YAML file with one entry per listed repository.
It preserves the terminal output and refuses to overwrite an existing file.
Here is an example after selecting GitLab for the organization repository.

```yaml
repos:
- name: dotfiles
  source: github
  destinations: []
- name: dotfiles
  owner: acme
  source: github
  destinations: [gitlab]
```

The second entry backs up `acme/dotfiles` to `mirror_github_acme_dotfiles` on GitLab.

Use `--default-target gl --default-target bitbucket` to set GitLab and Bitbucket
as destinations for every listed repository. You can use the same abbreviations
as `--provider`. Each destination appears once, sorted by full provider name
(`bitbucket`, then `gitlab`). Even without `--output`, the table includes a `TARGET`
column and JSON includes a `destinations` array. If you omit `--default-target`, fill in
the destinations manually in the [workspace configuration](docs/workspace.md#configuration-and-repository-selection).

### `sync`

Run from the workspace root. `--provider` selects one source and is required even
for an [offline preview](docs/cli.md#preview-synchronization).

```text
rcopy sync --provider <github|gitlab|bitbucket> [--config <file>] [--dry-run | [--yes] [--verbose]]
```

By default, sync reads `<provider>/config.yaml`. Use `--config` to read another
file. Local repositories always go under `<provider>/repos/` in the workspace.
Use `--dry-run` to preview or `--yes` to skip confirmation.
Sync prints the action and local path as each repository starts.
Add `--verbose` for destination actions and an `ok` line on success.
Repositories with `destinations: []` are cloned or pulled locally without pushing.

Each clone keeps `origin` for the source and [named Git remotes](docs/sync.md#git-remotes)
for destinations such as `gitlab` and `bitbucket`. Only destinations listed in
your configuration receive pushes.

## Development

From the checkout root, run `go run ./cmd/rcopy --help` to try the CLI.
`make build` writes `./rcopy`. Run `make check` to build and test all packages.

| Directory | Responsibility |
| --- | --- |
| `cmd/rcopy` | Command dispatch, flags, prompts, and output |
| `internal/keychain` | Credential storage and retrieval |
| `internal/provider` | Hosting APIs, authentication, and permission checks |
| `internal/workspace` | Workspace initialization, validation, and YAML files |
| `internal/mirror` | Planning and executing repository synchronization |
| `internal/git` | Cloning, fetching, managing remotes, and pushing |

## License

rcopy is licensed under the [Apache License, Version 2.0](LICENSE).
See [NOTICE](NOTICE) for attribution to Yury Antonov and Dmitry Karpenko.
