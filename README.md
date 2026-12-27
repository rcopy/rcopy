# rcopy

## Contents

- [Documentation index](docs/index.md)
- [Overview](#overview)
- [Setup](#setup)
- [Commands](#commands)
  - [`workspace init`](#workspace-init)
  - [`list`](#list)
  - [`sync`](#sync)
  - [`auth`](#auth)
  - [`keychain`](#keychain)
- [Installation](#installation)
- [License](#license)

## Overview

Use `rcopy` to check credentials, list repositories, and copy repositories between
GitHub, GitLab, and Bitbucket Cloud. See the [sync warning](#sync) before copying repositories.

## Setup

After [installation](#installation), save your credentials, check access, and list repositories.

```sh
rcopy keychain set --provider github
rcopy auth login --provider gh
rcopy list --provider gh
```

GitHub and GitLab store a token in the OS keychain. Bitbucket also stores a username
used as the workspace slug. See [Keychain](docs/keychain.md) for credential requirements.

## Commands

Run `rcopy --help` to print the command summary. Wherever `--provider` is accepted,
matching ignores case and accepts letters in order if they uniquely identify a provider.
For example, `GH`, `gl`, and `bb` work. `git` is ambiguous and returns an unknown provider error.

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
The current `sync` command does not use this workspace.

### `list`

```text
rcopy list [--provider <github|gitlab|bitbucket>] [--format <text|json>] [--output <file>]
```

Use `--provider` to list repositories from one provider. Omit it to query all
configured providers.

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

Fill in the destinations manually for the [planned sync workflow](docs/workspace.md#configuration-and-repository-selection).
The current `sync` command cannot read this export.

### `sync`

```text
rcopy sync
```

**Warning:** The current `sync` command clears its local storage directory without
confirmation and can delete and recreate existing destination repositories.
The optional `--yes` flag has no effect on this behavior. Unsupported arguments,
including `--dry-run`, cause an error before synchronization starts.

This legacy command pushes `master` over SSH to same-name repositories on every
other configured provider. It does not use the destinations from `list --output`.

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
See [repository permission checks](docs/permissions.md) for details.

### `keychain`

```text
rcopy keychain <set|status|remove> --provider <github|gitlab|bitbucket>
```

`set` saves credentials, `status` reports which fields are set, and `remove` deletes credentials
for the selected provider. `set` prompts without echo when run in a terminal. See [Keychain](docs/keychain.md)
for the fields each provider needs.

## Installation

Run `make install` to install the CLI at `~/.local/bin/rcopy`.

## License

rcopy is licensed under the [Apache License, Version 2.0](LICENSE).
See [NOTICE](NOTICE) for attribution to Yury Antonov and Dmitry Karpenko.
