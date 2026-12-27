# CLI commands

Run `rcopy --help` for the command summary. Use [`rcopy workspace init`](workspace.md)
to initialize the current directory.

## Credentials and authentication

Use [`keychain`](keychain.md) to manage local credentials and [`auth login`](authentication.md)
to check them with the provider. The supported names are `github`, `gitlab`, and `bitbucket`.

```text
rcopy keychain set --provider <github|gitlab|bitbucket>
rcopy keychain status --provider <github|gitlab|bitbucket>
rcopy keychain remove --provider <github|gitlab|bitbucket>
rcopy auth login --provider <github|gitlab|bitbucket>
```

- `--provider` is required for every provider-specific keychain or auth command. It accepts
  `github`, `gitlab`, or `bitbucket`. All commands, including `list`, ignore case and accept
  letters in order when they identify one provider. For example, `GH`, `gl`, and `bb` work.
  Ambiguous inputs such as `git` and unmatched inputs return an unknown provider error.
- `keychain set` securely prompts for and stores the selected provider's credential fields in the
  OS keychain. It must not put secret values in command arguments or shell history.
- `keychain status` reports whether the required fields are stored, without displaying their
  values.
- `keychain remove` removes only the selected provider's credentials.
- `auth login` uses the stored provider credentials to make a provider API request and reports
  whether they work. It does not replace credential setup; missing credentials should direct the
  user to the matching `keychain set --provider ...` command.

For the first iteration, every provider uses an API token; Bitbucket also uses a username for Git
remotes and repository workspace paths. Keep the provider-specific credential fields behind these commands so their
storage details do not become part of the sync configuration.

## Repository commands

```text
rcopy list [--provider <github|gitlab|bitbucket>] [--format <text|json>] [--output <file>]
rcopy sync [--yes]
```

- `list` shows repositories from configured providers. With `--provider`, it shows repositories
  from only that provider; without it, it shows repositories from all configured providers.
  Output defaults to aligned text columns; `--format json` emits an array of shared objects with
  `provider`, `name`, and `clone_url` fields.
- `--output <file>` also writes a new YAML sync configuration with one entry per listed
  repository. Each entry uses the original `name`, the full provider name as `source`,
  and `destinations: []`. Fill in the destinations manually. Without `--provider`, the
  file includes all configured providers. An empty listing produces `repos: []`.
  Existing files are preserved and cause an error. `--format` controls stdout only.
- The [current `sync`](../README.md#sync) runs without confirmation. It accepts `--yes` and rejects
  unsupported arguments before making changes. The [workspace workflow](sync.md)
  describes the planned preview and confirmation behavior.

[Documentation index](index.md)
