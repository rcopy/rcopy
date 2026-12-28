# Token validation and expiration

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
only when all four [repository checks](permissions.md) pass. Otherwise print `Token ready: NO`.

## Exit status

Invalid arguments, missing credentials, keychain errors, and failed authentication
produce an error on stderr and exit status 1. No permission report is printed.
For HTTP 401, check whether the stored token is valid and unexpired. To replace it,
run `rcopy keychain set --provider <provider>`.

Successful authentication exits with status 0 even when the report ends with
`Token ready: NO`. Check the rows marked `NO` to see which capabilities were
denied or could not be verified.

## Bitbucket Cloud expiration lookup

Retrieving Bitbucket token expiration is **out of scope for the current release**.
The personal Bitbucket API token used for repository operations cannot be granted
the Atlassian administration scope `read:tokens:admin`.

To retrieve `expiresAt` through the [Atlassian organization API](https://developer.atlassian.com/cloud/admin/api-access/rest/api-group-api-token/),
an organization administrator would need to [create a separate organization API key](https://support.atlassian.com/organization-administration/docs/manage-an-organization-with-the-admin-apis/)
with `read:tokens:admin`. The request also requires the organization ID.
`rcopy` does not request or store this second credential. Its absence has no effect
on repository permission checks or token readiness.

[Documentation index](index.md)
