# Keychain

`rcopy` stores provider credentials in the operating system keychain. Credential values are read
interactively without echo when stdin is a terminal; they can also be piped to `set` for scripted
setup. Values are never accepted as command arguments.

```text
rcopy keychain set --provider <github|gitlab|bitbucket>
rcopy keychain status --provider <github|gitlab|bitbucket>
rcopy keychain remove --provider <github|gitlab|bitbucket>
```

GitHub and GitLab each store one API token. Bitbucket stores your Atlassian account email and an
API token, both under the `email` and `token` fields. `status` shows whether each required field is
set without displaying its value. `remove` affects only the selected provider.
