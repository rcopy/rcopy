# Repository permission checks

[`auth login`](authentication.md) runs four independent checks for the selected provider. Show the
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

## Provider checks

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

## Scope information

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

[Documentation index](index.md)
