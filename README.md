# rcopy

## Contents

- [Overview](#overview)
- [Setup](#setup)
- [Commands](#commands)
  - [`list`](#list)
  - [`plan`](#plan)
  - [`sync`](#sync)
  - [`auth`](#auth)
  - [`keychain`](#keychain)
- [Installation](#installation)

## Overview

Use `rcopy` to check credentials, list repositories, and copy repositories between
GitHub, GitLab, and Bitbucket Cloud. The current [sync command](#sync) uses a
provider-based `.config` and pushes `master` to same-name repositories.

## Setup

After [installation](#installation), try one provider without creating a configuration file.

```sh
rcopy keychain set --provider github
rcopy auth login --provider gh
rcopy list --provider gh
```

GitHub and GitLab store a token in the OS keychain. Bitbucket also stores a username
used as the workspace slug. See [Keychain](docs/keychain.md) for credential requirements.

For multi-provider listing or synchronization, copy [.config_template](.config_template)
to `.config` in the checkout root and replace the placeholders. Run these commands
from the checkout or a subdirectory. `list` and `sync` read an optional `.secret`
from the same root. Nonempty keychain values override the corresponding file fields.
`auth login` uses only the keychain.

## Commands

Run `rcopy --help` to print the command summary. Wherever `--provider` is accepted,
matching ignores case and accepts letters in order if they uniquely identify a provider.
For example, `GH`, `gl`, and `bb` work. `git` is ambiguous and returns an unknown provider error.
Use full lowercase names in configuration files.

### `list`

```text
rcopy list [--provider <github|gitlab|bitbucket>] [--format <text|json>] [--output <file>]
```

Lists all repositories returned by each selected provider, including repositories
outside the configured sync list. Without `--provider`, all providers in `.config`
are queried. With `--provider`, the provider must appear in `.config` if that file
exists. Without a config file, a single-provider listing defaults to HTTP clone URLs.

The default output is a table. `--format json` prints an array of objects with
`provider`, `name`, and `clone_url` fields.

```sh
rcopy list --provider gh --output repos.yaml
```

`--output` also writes a new YAML file with one entry per listed repository.
It preserves the terminal output and refuses to overwrite an existing file.

```yaml
repos:
- name: dotfiles
  source: github
  destinations: []
```

Fill in the destinations manually for the [planned sync workflow](docs/doc.md#configuration-and-repository-selection).
The current `sync` command cannot read this export. Keep it separate from `.config`.

### `plan`

```text
rcopy plan
```

This command is a placeholder and is not implemented yet.

### `sync`

```text
rcopy sync
```

**Warning:** `sync` deletes and recreates the entire `storage.path` directory without
confirmation. Use an existing, dedicated scratch directory with an absolute path.
The `cleanup` strategy also deletes existing destination repositories before recreating
them. Review the configuration before running. The CLI currently ignores arguments
after `sync`, including `--yes` and `--help`.

For every repository listed under `providers.<provider>.repos` in `.config`, the
command clones from that provider and targets every other configured provider.
It uses the original repository name on each destination. It does not add a
`mirror_` prefix or read per-repository destinations.

- Set `init.name` to `newif` to reuse existing repositories and create missing ones.
- Set each provider's `prototype` to `ssh` or `http` for cloning. Pushes always use SSH.
  Configure Git and SSH access separately from the API tokens.
- For GitHub and GitLab destinations, supply the account name in `.secret` under
  `github.user` or `gitlab.user` to build the SSH remote URL.

The command runs `git push -u <provider> master`. A clone with only a local `main`
branch will fail at this step. Other branches and tags are not explicitly pushed.

### `auth`

```text
rcopy auth login --provider <github|gitlab|bitbucket>
```

Authenticates with the stored credentials and reports granted scopes when available,
token expiration, and repository list, read, write, and creation checks. Bitbucket
expiration is reported as `unavailable`. Expiration is informational.

`Token ready: YES` requires all four checks to pass. A successful login can still
report `Token ready: NO` and exit successfully if a permission is denied or cannot
be confirmed. The checks do not push changes, create repositories, or test SSH access.
See [repository permission checks](docs/doc.md#repository-permission-checks) for details.

### `keychain`

```text
rcopy keychain <set|status|remove> --provider <github|gitlab|bitbucket>
```

`set` saves credentials, `status` reports which fields are set, and `remove` deletes credentials
for the selected provider. `set` prompts without echo when run in a terminal. See [Keychain](docs/keychain.md)
for the fields each provider needs.

## Installation

Run `make install` to install the CLI at `~/.local/bin/rcopy`.
