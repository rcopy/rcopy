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

`rcopy` is a command line tool for synchronizing Git repositories across GitHub, GitLab, and
Bitbucket. Its configuration identifies the repositories hosted by each provider. During sync,
repositories listed under each provider are copied to the other configured providers.

## Setup

1. Save credentials for each provider in the OS keychain with
   `rcopy keychain set --provider <github|gitlab|bitbucket>`.
2. Create `.config` from `.config_template` and set the providers, repositories, clone protocol,
   storage path, and initialization strategy.

The CLI uses keychain credentials when available. An existing `.secret` file is supported as a
fallback. See [Keychain](docs/keychain.md) for credential commands and provider requirements.

## Commands

Run `rcopy --help` to print the command summary.

### `list`

```text
rcopy list [--provider <github|gitlab|bitbucket>] [--format <text|json>] [--output <file>]
```

Lists repository names and clone URLs from configured providers. `--provider` limits the output
to one provider. Listing one provider can work without `.config`; listing all providers requires
it. Output is a table by default. JSON output contains `provider`, `name`, and `clone_url` fields.

Use `rcopy list --provider gh --output repos.yaml` to also export a new YAML file for the
upcoming sync command. Each listed repository starts with `destinations: []` for you to edit.
Omit `--provider` to include all configured providers. The command refuses to overwrite an
existing file. Keep the export separate from the current `.config`.

### `plan`

```text
rcopy plan
```

This command is a placeholder and is not implemented yet.

### `sync`

```text
rcopy sync
```

Runs synchronization using `.config`: it clones each configured repository from its provider,
creates the repository on the other configured providers, and pushes the repository there. The
configured storage path is cleared and recreated during a run.

### `auth`

```text
rcopy auth login --provider <github|gitlab|bitbucket>
```

Checks the selected provider credentials stored in the OS keychain by making an API request.

### `keychain`

```text
rcopy keychain <set|status|remove> --provider <github|gitlab|bitbucket>
```

`set` saves credentials, `status` reports which fields are set, and `remove` deletes credentials
for the selected provider. `set` prompts without echo when run in a terminal. See [Keychain](docs/keychain.md)
for the fields each provider needs.

## Installation

Run `make install` to install the CLI at `~/.local/bin/rcopy`.
