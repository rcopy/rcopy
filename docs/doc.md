# rcopy documentation

## Goal

Make rcopy a clear and safe tool for copying personal Git repositories between GitHub, GitLab, and Bitbucket.

The first iteration supports personal accounts only. Organization and group repositories are out of scope.

## Interface

Build the CLI as the primary interface. Keep its commands usable in scripts and CI. A TUI can be added later as a guided interface over the same plan and sync operations.

Proposed workflow:

1. `rcopy list` shows available repositories from configured providers.
2. `rcopy plan` displays the source, destinations, and changes that would be made.
3. `rcopy sync` performs the planned copy and reports progress and errors.

Interactive sync should show the plan before changing remote repositories. Automation can opt into proceeding with a `--yes` flag.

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
rcopy plan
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
- `plan` shows each configured repository's source, destinations, and planned changes. It uses the
  source and destination providers in the repository configuration, so it has no `--provider` flag.
- `sync` performs the configured plan and reports progress and errors. Interactive use shows the
  plan before making changes; `--yes` lets scripts proceed without a confirmation prompt. Like
  `plan`, it uses the providers in the repository configuration and has no `--provider` flag.

## Configuration and repository selection

Configure each repository explicitly with one source provider and a list of destination providers. Do not infer that every configured provider is a destination.

Run `rcopy list --provider gh --output repos.yaml` to generate a starting point for the
upcoming sync command. Choose the output filename with `--output`. The current
`sync` command cannot read this format.
For example, after adding two destinations for `dotfiles`, the configuration looks like this.

```yaml
repos:
  - name: dotfiles
    source: github
    destinations:
      - gitlab
      - bitbucket
```

Provider credentials remain configured separately from repository sync rules.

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

Show the generated name in `rcopy plan` and use it for destination lookups,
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
