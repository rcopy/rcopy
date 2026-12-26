## rcopy
rcopy is a command line tool for synchronizing git repositories in different hostings.
You can choose main hosting for each repository.
When you run the tool repository from main hosting duplicated to another

### local start
1. Create `.secret` file in root of project (see `.secret_template`)
2. Set the required credentials for each provider (GitHub/GitLab API token; Bitbucket username
   and API token)
3. If you don't want to use any hosting - remove it from config

### tokens
How to get token from each repository?   
**TODO** to describe it

### status
Now project is in development.

* [x] list repositories and clone URLs from supported providers
* [ ] get repo from every hosting 
* [ ] synchronizing repos from hosting to another

### supported hosting
* Github
* Gitlab
* Bitbucket

### CLI

Credentials can be stored in the OS keychain with `rcopy keychain set --provider <github|gitlab|bitbucket>`.
See [Keychain](docs/keychain.md) for status and remove commands.

List all available repositories from configured providers with `rcopy list`, or select one provider
with `rcopy list --provider github` (also supports `gitlab` and `bitbucket`). Provider-specific
listing works without `.config`; it uses the stored keychain credentials and prints each repository
name and clone URL. Listing all providers requires `.config`. Text output is the default; use
`rcopy list --format json` for JSON objects with `provider`, `name`, and `clone_url` fields.

Use `rcopy sync` to run the configured repository synchronization.

### Installation

Run `make install` to install the CLI at `~/.local/bin/rcopy`.
