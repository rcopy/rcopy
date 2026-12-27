# Planned workspace synchronization

The CLI does not currently implement `sync`. This page describes the planned workflow.

## Preview and execution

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

In the [workspace example](workspace.md#configuration-and-repository-selection), `github/repos/dotfiles/` supplies both [remote mirrors](mirrors.md) named
`mirror_github_dotfiles`. Neither destination needs a local copy of the mirror.

Keep local repositories between runs. Removing a configuration entry or clearing
its destinations leaves existing copies untouched. If a source disappears, report
the failure and preserve the local copy and remote mirrors.

## First-iteration sync behavior

- Copy the source repository's default branch to each destination.
- Create every missing destination as a [private mirror](mirrors.md#mirror-visibility), even for a public source. Confirm private visibility before pushing.
- Push to an existing destination repository without deleting or recreating it.
- Do not delete remote repositories or local data as part of sync.
- Show planned repository creation and pushes before execution.
- Write planned actions and progress to stdout. Write conflicts and errors to
  stderr. When an error causes a skip, identify the affected source, any
  affected destinations, and the reason for the skip. Repositories with no
  configured destinations are silently skipped.

The first iteration does not promise to sync non-default branches or tags. Conflicting histories at an existing destination should surface as a Git push error; rcopy should not overwrite them automatically.

## Later considerations

- Add a TUI for interactive repository and destination selection.
- Consider all-branch and tag synchronization.
- Consider organization and group repository support.
- Define an explicit, separately confirmed workflow if destructive replacement is needed.

[Documentation index](index.md)
