# Workspace workflow

`rcopy workspace init` creates the directory layout. `rcopy sync --provider gh --dry-run` previews
[synchronization](sync.md) for GitHub from the workspace root.

## Initialize the current directory

Save provider credentials in the OS keychain, then run `rcopy workspace init` in
the empty directory that should become the workspace root. Without a regular
`.rcopy-workspace` marker, any existing entry (including hidden files) causes
initialization to stop with exit status 1 before keychain access or filesystem changes.

```sh
rcopy keychain set --provider github
rcopy keychain set --provider gitlab
rcopy auth login --provider gh
rcopy auth login --provider gl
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
rcopy auth login --provider bb
rcopy workspace init
```

This adds `bitbucket/repos/`. Initialization neither exports configuration files
nor clones repositories. Leaving `config.yaml` absent allows the first export to
create it without overwriting user edits.

## Configuration and repository selection

From the workspace root, export one file per source provider. For example, to
copy repositories from GitHub to GitLab and Bitbucket, start with GitHub alone.

```sh
rcopy list --provider gh --output github/config.yaml
```

Sync reads the configuration as YAML regardless of the file extension.
If the YAML is malformed or contains an unknown field, sync prints the filename
and parser details to stderr and exits with status 1 before making changes.
For example, an unfinished list such as `repos: [` produces this error.

```text
github/config.yaml: expected valid YAML: line 1: did not find expected node content
```

Edit `github/config.yaml` to choose destinations for each repository. The required
`--provider` flag selects the source. The optional `source` field must match
the full provider name. Each repository starts with `destinations: []`. An empty list
keeps the local copy up to date without pushing to any provider.

```yaml
repos:
  - name: dotfiles
    destinations:
      - gitlab
      - bitbucket
  - name: dotfiles
    owner: acme
    destinations: [gitlab]
  - name: experiments
    destinations: []
```

Use the repository slug from the clone URL as `name`. Omit `owner` or leave it
empty for the authenticated account (the configured workspace on Bitbucket).
For other sources, set `owner` to the full namespace, such as `acme` or
`acme/platform` for a nested GitLab group. The second entry above selects
`https://github.com/acme/dotfiles.git` and creates the local copy under
`github/repos/acme/dotfiles/`. The owner applies only to the source.

For older exports, check the clone URLs with `rcopy list` and add missing
owners before syncing. Sync selects repositories visible to the configured
credentials. Bitbucket listing is limited to the configured workspace.

Repeat the export for other source providers as needed. A provider directory alone
does not select any repositories or make that provider a destination.

[Documentation index](index.md)
