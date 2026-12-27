# Workspace workflow

`rcopy workspace init` creates the directory layout. Workspace discovery and
[workspace-based synchronization](sync.md) are planned. The current `sync` command cannot
read workspace configurations.

## Initialize the current directory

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

## Configuration and repository selection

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

[Documentation index](index.md)
