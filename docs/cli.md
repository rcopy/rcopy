# CLI commands

Run `rcopy --help` for the command summary.

## Exit status and errors

Scripts should treat any nonzero exit status as a failure. Read stderr for the
diagnostic, which explains what failed and how to fix it when a remedy is known.

| Status | Meaning |
| --- | --- |
| 0 | The command completed successfully. |
| 1 | A recognized command received invalid arguments or failed during execution. |
| 2 | The top-level command is unknown. |

A successful check can report a negative result. For example, `keychain status`
can report `not set`, and `auth login` can report `Token ready: NO` after
successful authentication. Both cases return 0.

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

## Initialize a workspace

Run `rcopy workspace init` in an empty directory to create a [workspace](workspace.md)
for providers with stored credentials. From the workspace root, export a configuration
for each source provider with `list`.

## Repository commands

```text
rcopy list [--provider <github|gitlab|bitbucket>] [--format <text|json>] [--default-target <provider>]... [--output <file>]
```

- `list` uses only the OS keychain. With `--provider`, it reads credentials for that provider
  alone. Without it, it queries every provider with complete credentials, skipping incomplete
  entries. Missing credentials for an explicit provider or an empty provider selection cause
  an error. No workspace or configuration file is required. Clone URLs use HTTPS.
  Output defaults to aligned text columns; `--format json` emits an array of shared objects with
  `provider`, `name`, and `clone_url` fields. JSON and YAML include `owner` for
  repositories outside the default account. The table shows these as `owner/name`.
- `--default-target gl` sets GitLab as a destination for every listed repository.
  Repeat the flag for multiple destinations, as in `--default-target gl --default-target bitbucket`.
  Destinations appear once each, sorted alphabetically by full provider name.
  It accepts the same abbreviations as `--provider` and adds a `TARGET` column to text,
  a `destinations` array to JSON, and the same destinations to any YAML export.
- `--output <file>` also writes a new YAML sync configuration with one entry per listed
  repository. Each entry uses the repository slug as `name`, the full provider name as `source`,
  and `destinations: []` by default. Without `--provider`, the file includes all
  configured providers. An empty listing produces `repos: []`.
  Existing files are preserved and cause an error. `--format` controls stdout only.

If argument validation, credential lookup, a provider request, or output fails,
`rcopy list` reports the error on stderr and exits with status 1. A provider
failure identifies the provider and stops the entire listing before any
repositories are printed or exported. The YAML export runs before stdout is
written, so the file may exist even if writing to stdout fails.

## Preview synchronization

Run from the [workspace](workspace.md) root containing `.rcopy-workspace`.
Every sync requires one source provider, including dry runs.

```sh
rcopy sync --provider gh --dry-run
rcopy sync --provider gh --config ../backup.yaml --dry-run
```

The first command reads only `github/config.yaml`. The second reads only
`../backup.yaml`. Both use `github/repos/` for local copies. A missing file
or invalid configuration stops sync with exit status 1 before any changes.
Repositories with empty destination lists sync locally only.

The preview shows a clone for a missing local directory or a pull for an
existing local-only copy. For existing mirrors it shows a fetch and each push. The preview goes
to stdout. Errors and conflicts go to stderr.

The preview runs offline without credentials or writes. It assumes existing
directories are clones and shows private mirror creation as conditional.
It cannot verify remote names, permissions, or Git history.

## Synchronize repositories

Run `rcopy sync --provider gh` to review the plan and confirm it with `y` or `yes`.
Use the same `--config` as in the preview. Add `--yes` for unattended runs.
Sync prints the action and local path as each repository starts.
Add `--verbose` for destination actions and an `ok` line on success.
Errors go to stderr in either mode.
Git fetches update remote-tracking branches and leave local edits alone.
Only the source default branch is pushed. A failed push leaves other destinations
eligible for [synchronization](sync.md) and the command exits with an error.

[Documentation index](index.md)
