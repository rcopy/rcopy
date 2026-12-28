# Workspace synchronization

Each sync backs up the source repository’s default branch and its commit history.
Other branches, tags, issues, and pull requests are outside the backup.

Treat mirrors as read-only replicas. If you need to enforce read-only access for
other users, set permissions on the destination provider and keep write access
for the account running `rcopy`. Changes made directly to a mirror never flow
back to the source. If the histories diverge, the push fails and the mirror
keeps its commits.

## Preview and execution

Install Git and configure the provider credentials in the [keychain](keychain.md).

Run from the directory containing the regular `.rcopy-workspace` file.
Specify the source with `--provider` on every run. For GitHub, the default
configuration is `github/config.yaml`. To read a different file, pass an absolute
path or a path relative to the workspace root with `--config`. The location of
the configuration never changes where sync stores repositories.

1. `rcopy sync --provider gh --dry-run` previews each source, destination mirror name, action,
   and configuration conflict. It does not inspect Git remotes or change files.
2. `rcopy sync --provider gh` shows the same preview and asks for confirmation. Use `rcopy sync --provider gh --yes`
   for unattended runs.
3. Clone each selected source once under `<provider>/repos/<name>/`. When the configuration
   specifies an `owner`, use `<provider>/repos/<owner>/<name>/`. Nested groups keep their directory structure.
   On later runs, fetch updates into the same local copy. Push the default branch
   from that copy to each selected destination.

In the [workspace example](workspace.md#configuration-and-repository-selection), `github/repos/dotfiles/` supplies both [remote mirrors](mirrors.md) named
`mirror_github_dotfiles`. Neither destination needs a local copy of the mirror.

Keep local repositories between runs. Removing an entry leaves its copies untouched.
With `destinations: []`, sync clones the repository on the first run and
fast-forwards the checked-out default branch on later runs. If another branch
is checked out or histories diverge, sync reports an error and continues. If a source disappears, report
the failure and preserve the local copy and remote mirrors.

## Git remotes

Each local clone keeps `origin` for the source. During sync, rcopy adds a remote
for each configured destination using its full provider name. To inspect the
[example workspace](workspace.md#configuration-and-repository-selection), run

```sh
git -C github/repos/dotfiles remote -v
```

Here, `origin` points to GitHub’s `dotfiles`. The `gitlab` and `bitbucket` remotes
each point to `mirror_github_dotfiles` on their respective providers.
Sync pushes the fetched default branch from `origin`, so local commits stay local.

Before pushing, rcopy checks that the destination remote has exactly one fetch
URL and one push URL, both matching the mirror URL. A mismatch leaves that
remote unchanged. Sync reports the conflict and continues with other destinations.
If `origin` points to a different source, sync skips the entire repository.

Only destinations in the YAML file receive pushes. Removing a destination
leaves both the local Git remote and the hosted mirror in place.

## First-iteration sync behavior

- Copy the source repository's default branch to each destination.
- Create every missing destination as a [private mirror](mirrors.md#mirror-visibility), even for a public source. Confirm private visibility before pushing.
- Push to an existing destination repository without deleting or recreating it.
- Do not delete remote repositories or local data as part of sync.
- Preview planned repository creation and pushes before confirmation.
- Print the action and local path to stdout as each repository starts. With `--verbose`, also print
  destination actions and an `ok` line on success. Write conflicts and errors to
  stderr. When an error causes a skip, identify the affected source, any
  affected destinations, and the reason for the skip.

## Later considerations

- Add a TUI for interactive repository and destination selection.
- Consider all-branch and tag synchronization.
- Define an explicit, separately confirmed workflow if destructive replacement is needed.

[Documentation index](index.md)
