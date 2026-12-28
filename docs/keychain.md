# Keychain

`rcopy` stores provider credentials in the operating system keychain. Credential values are read
interactively without echo when stdin is a terminal; they can also be piped to `set` for scripted
setup. Values are never accepted as command arguments.

```text
rcopy keychain set --provider <github|gitlab|bitbucket>
rcopy keychain status --provider <github|gitlab|bitbucket>
rcopy keychain remove --provider <github|gitlab|bitbucket>
```

GitHub and GitLab each store one API token. Bitbucket stores your Bitbucket username and API token.
The username is used for Git remotes and repository workspace paths. REST API requests use the API
token as a Bearer token and do not require an email address. Give the token the Bitbucket API scopes
needed for the operations you use: repository read for listing repositories and the login check,
repository admin for creating them, and repository delete for removing them. See Atlassian's [API token
guide](https://support.atlassian.com/bitbucket-cloud/docs/using-api-tokens/) and [API token
permissions](https://support.atlassian.com/bitbucket-cloud/docs/api-token-permissions/). `status`
shows whether each required field is set without displaying its value. `remove` affects only the
selected provider.

Invalid arguments, credential input errors, and OS keychain failures cause
`rcopy keychain` to print an error to stderr and exit with status 1. For example,
a locked keychain can produce `github: cannot read token from OS keychain: keychain locked`.

A missing credential is a normal result for `status` and `remove`. Both exit
with status 0 in that case, and `status` prints `not set` for the missing field.

[Documentation index](index.md)
