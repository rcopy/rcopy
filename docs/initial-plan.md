# Initial product plan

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

## Configuration and repository selection

Configure each repository explicitly with one source provider and a list of destination providers. Do not infer that every configured provider is a destination.

Example:

```yaml
repos:
  - name: dotfiles
    source: github
    destinations:
      - gitlab
      - bitbucket
```

Provider credentials remain configured separately from repository sync rules.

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
