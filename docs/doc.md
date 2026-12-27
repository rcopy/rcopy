# rcopy documentation

## Goal

Make rcopy a clear and safe tool for copying personal Git repositories between GitHub, GitLab, and Bitbucket.

The first iteration supports personal accounts only. Organization and group repositories are out of scope.

## Interface

Build the CLI as the primary interface. Keep its commands usable in scripts and CI. A TUI can be added later as a guided interface over the same sync workflow.

The [workspace workflow](#workspace-workflow) describes initialization and the planned
sync workflow. See the [README](../README.md#commands) for current CLI behavior.

## CLI commands and subcommands

Use the `catalog-cli` command shape as a model: keep local credential management under `keychain`,
and use `auth login` for a live check against a provider. Provider names in commands match the
configuration names: `github`, `gitlab`, and `bitbucket`.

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

## Token validation and expiration

`auth login` checks the stored credential with the selected provider. If authentication
fails, stop before printing the permission report. After a successful login, show the
granted scopes when available, then the expiration line before the repository details.

```text
Token expires: 2027-06-15 (170 days remaining)
```

Count calendar days from today in UTC. Show `Token expires: unavailable` for missing
or unrecognized dates. This does not imply that the token never expires. Reuse the
existing login responses without requesting additional credentials or permissions.

| Provider | Expiration source |
| --- | --- |
| GitHub | Read the [`GitHub-Authentication-Token-Expiration` header](https://github.blog/changelog/2021-07-26-expiration-options-for-personal-access-tokens/) from `GET /user`. |
| GitLab | Read [`expires_at`](https://docs.gitlab.com/api/personal_access_tokens/) from `GET /api/v4/personal_access_tokens/self` alongside the scopes. |
| Bitbucket Cloud | Show `Token expires: unavailable`. |

Expiration is informational. End the report with a blank line and `Token ready: YES`
only when all four repository checks pass. Otherwise print `Token ready: NO`.

### Bitbucket Cloud expiration lookup

Retrieving Bitbucket token expiration is **out of scope for the current release**.
The personal Bitbucket API token used for repository operations cannot be granted
the Atlassian administration scope `read:tokens:admin`.

To retrieve `expiresAt` through the [Atlassian organization API](https://developer.atlassian.com/cloud/admin/api-access/rest/api-group-api-token/),
an organization administrator would need to [create a separate organization API key](https://support.atlassian.com/organization-administration/docs/manage-an-organization-with-the-admin-apis/)
with `read:tokens:admin`. The request also requires the organization ID.
`rcopy` does not request or store this second credential. Its absence has no effect
on repository permission checks or token readiness.

## Repository permission checks

Extend `auth login` with four independent checks for the selected provider. Show the
repository and default branch used for repository-specific checks. Do not create a
repository or push changes during validation.

```text
GitLab                 Result  Required scope or permission
List repositories      YES     read_api
Read repository        YES     read_repository
Write to repository    YES     write_repository
Create repository      NO      api
```

Report `YES` when the operation succeeds or the provider confirms permission for the
credential and target. Report `NO` for denial or insufficient evidence and give the
reason, including when there is no repository to check. A successful list request
can return zero repositories. Listing metadata alone does not confirm access to code.

### Provider checks

| Provider | List repositories | Read repository | Write to repository | Create private repository |
| --- | --- | --- | --- | --- |
| GitHub | `GET /user/repos` | Read root contents | Check `permissions.push` and token write access | Check personal repository creation permission |
| Bitbucket Cloud | `GET /2.0/repositories/{workspace}` | Read `/src` | Check membership in the workspace list filtered by `role=contributor` and token write access | Check the token’s repository admin scope |
| GitLab | `GET /api/v4/projects?membership=true` | Read repository files | Check default branch `can_push` and token write access | Check personal project creation rights and API access |

For Bitbucket, `Create repository YES` confirms the token has `admin:repository:bitbucket`
or `repository:admin`. Login does not request workspace permissions or create a test
repository. Workspace policies can still prevent creation.

Account rights alone cannot confirm token access. Permission checks cannot guarantee
that a later push or creation will succeed.

### Scope information

Always show the documented requirement beside each result. These examples cover private
repositories and Git over HTTPS. Broader grants can satisfy narrower requirements.

| Credential | List | Read | Write | Create |
| --- | --- | --- | --- | --- |
| GitHub classic PAT | `repo` | `repo` | `repo` | `repo` |
| GitHub fine-grained PAT | Metadata (read) | Contents (read) | Contents (write) | Repository creation (write) |
| Bitbucket Cloud API token | `read:repository:bitbucket` | `read:repository:bitbucket` | `write:repository:bitbucket` | `admin:repository:bitbucket` |
| GitLab PAT | `read_api` | `read_repository` | `write_repository` | `api` |

Show actual grants separately when available through GitHub's `X-OAuth-Scopes`
header for classic tokens or GitLab's `GET /api/v4/personal_access_tokens/self`.
Do not infer grants from the requirements table.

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
- The current `sync` runs without confirmation. It accepts `--yes` and rejects
  unsupported arguments before making changes. The [workspace workflow](#workspace-workflow)
  describes the planned preview and confirmation behavior.

## Workspace workflow

`rcopy workspace init` creates the directory layout. Workspace discovery and
workspace-based synchronization are planned. The current `sync` command cannot
read workspace configurations.

### Initialize the current directory

Save provider credentials in the OS keychain, then run `rcopy workspace init` in
the empty directory that should become the workspace root. Without a regular
`.rcopy-workspace` marker, any existing entry (including hidden files) causes
initialization to stop with exit status 1 before keychain access or filesystem changes.

```sh
rcopy keychain set --provider github
rcopy keychain set --provider gitlab
mkdir -p ~/repositories
cd ~/repositories
rcopy workspace init
```

Create an empty `.rcopy-workspace` marker in the current directory, even if no
credentials are available. For each provider with all required keychain fields
set, create a directory using its full lowercase name and an empty `repos/`
subdirectory. GitHub and GitLab require a token. Bitbucket requires both a username
and a token. Skip providers with missing fields. Use `auth login` separately to
verify credentials. Never write credentials into the workspace.

With only GitHub and GitLab credentials, the initial layout is:

```text
~/repositories/
├── .gitignore
├── .rcopy-workspace
├── github/
│   └── repos/
└── gitlab/
    └── repos/
```

Create a root `.gitignore` even when no providers are available. For each initialized
provider, add a rule such as `/github/repos/`. This keeps local clones out of Git
while allowing `github/config.yaml` and other provider configurations to be tracked.
Reruns append only missing rules and preserve existing entries and comments.

Initialization is idempotent. A rerun requires the existing `.rcopy-workspace`
marker and adds missing directories and ignore rules. It preserves existing configuration files,
local repositories, and unrelated files. Removing credentials never removes a
provider directory. To add Bitbucket later, run these commands from the same root.

```sh
rcopy keychain set --provider bitbucket
rcopy workspace init
```

This adds `bitbucket/repos/`. Initialization neither exports configuration files
nor clones repositories. Leaving `config.yaml` absent allows the first export to
create it without overwriting user edits.

### Configuration and repository selection

From the workspace root, export one file per source provider. For example, to
copy repositories from GitHub to GitLab and Bitbucket, start with GitHub alone.

```sh
rcopy list --provider gh --output github/config.yaml
```

Edit `github/config.yaml` to choose destinations for each repository. The directory
name supplies the source provider, so workspace entries omit `source`. The current
standalone exporter includes `source`. Omit that field when preparing the planned
workspace format. Each repository starts with `destinations: []`. An empty list
skips both cloning and synchronization.

```yaml
repos:
  - name: dotfiles
    destinations:
      - gitlab
      - bitbucket
  - name: experiments
    destinations: []
```

Repeat the export for other source providers as needed. A provider directory alone
does not select any repositories or make that provider a destination.

### Preview and synchronize (planned)

Run `rcopy sync` from the root or any subdirectory. Find the nearest
`.rcopy-workspace` by walking up from the current directory. Resolve workspace
paths relative to that root and keep managed files inside it. If no marker is
found, stop before making changes.

1. `rcopy sync --dry-run` previews each source, destination mirror name, action,
   and conflict without changing local files or remote repositories.
2. `rcopy sync` shows the same preview and asks for confirmation. Use `rcopy sync --yes`
   for unattended runs.
3. Clone each selected source once under `<provider>/repos/<original_repo_name>/`.
   On later runs, fetch updates into the same local copy. Push the default branch
   from that copy to each selected destination.

For the example above, `github/repos/dotfiles/` supplies both remote mirrors named
`mirror_github_dotfiles`. Neither destination needs a local copy of the mirror.

Keep local repositories between runs. Removing a configuration entry or clearing
its destinations leaves existing copies untouched. If a source disappears, report
the failure and preserve the local copy and remote mirrors.

## Naming mirrored repositories

For the upcoming sync command, derive each destination repository name from the
configured source. Use the same name on every destination.

```text
mirror_<original_provider>_<original_repo_name>
```

- Start with the literal prefix `mirror_`.
- Use the full lowercase source provider name (`github`, `gitlab`, or `bitbucket`).
  CLI abbreviations such as `gh` never appear in the generated prefix.
- Add one underscore, then copy the original repository name without the owner
  or workspace. Preserve its spelling, case, hyphens, dots, and underscores.
- Keep the original name in the configuration. The source repository keeps its
  name, and no destination name needs to be configured.

| Source provider | Original repository | Destination provider | Mirror name |
| --- | --- | --- | --- |
| GitHub | `dotfiles` | GitLab | `mirror_github_dotfiles` |
| GitHub | `dotfiles` | Bitbucket | `mirror_github_dotfiles` |
| GitLab | `dotfiles` | Bitbucket | `mirror_gitlab_dotfiles` |
| Bitbucket | `my_app-v2` | GitHub | `mirror_bitbucket_my_app-v2` |

When reading a mirror name, split only at the first two underscores. For example,
`mirror_bitbucket_my_app-v2` identifies `bitbucket` as the source provider and
`my_app-v2` as the complete original name. The prefix signals the repository's
intended purpose. Anyone can create a matching name, so it cannot prove that
`rcopy` created the repository.

Show the generated name in `rcopy sync --dry-run` and use it for destination lookups,
creation, and pushes. In the example above, a repository named `dotfiles` on
GitLab is separate from `mirror_github_dotfiles` and must remain untouched.
Check the destination's naming rules and account for URL slug normalization.
If the name is invalid or two sources resolve to the same destination path,
report the conflict before writing to that path.

The `mirror_` prefix describes the repository's purpose. The first iteration
copies only the source's default branch.

## First-iteration sync behavior

- Copy the source repository's default branch to each destination.
- Create a missing destination repository as private.
- Push to an existing destination repository without deleting or recreating it.
- Do not delete remote repositories or local data as part of sync.
- Show planned repository creation and pushes before execution.
- Report failures per repository and destination so users can see what completed.

The first iteration does not promise to sync non-default branches or tags. Conflicting histories at an existing destination should surface as a Git push error; rcopy should not overwrite them automatically.

## Later considerations

- Add a TUI for interactive repository and destination selection.
- Consider all-branch and tag synchronization.
- Consider organization and group repository support.
- Define an explicit, separately confirmed workflow if destructive replacement is needed.
