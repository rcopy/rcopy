# Naming mirrored repositories

For the [sync command](sync.md), derive each destination repository name from the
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

Show the generated name in `rcopy sync --provider gh --dry-run` and use it for destination lookups,
creation, and pushes. In the example above, a repository named `dotfiles` on
GitLab is separate from `mirror_github_dotfiles` and must remain untouched.
Check the destination's naming rules and account for URL slug normalization.
If the name is invalid or two sources resolve to the same destination path,
report the conflict before writing to that path.

The `mirror_` prefix describes the repository's purpose. The first iteration
copies only the source's default branch.

## Mirror visibility

Every new mirror must be private, even when the source is public. The provider
clients request private visibility and check the creation response.

| Destination | Required visibility |
| --- | --- |
| GitHub | `private: true` |
| GitLab | `visibility: "private"` |
| Bitbucket Cloud | `is_private: true` |

If the provider omits visibility or reports another value, creation returns an
error. The remote repository may already exist. Stop before pushing any content
and report the destination for inspection.

[Documentation index](index.md)
