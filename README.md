## rcopy
rcopy is a command line tool for synchronizing git repositories in different hostings.
You can choose main hosting for each repository.
When you run the tool repository from main hosting duplicated to another

### local start
1. Create `.secret` file in root of project (see `.secret_template`)
2. Set the required credentials for each provider (GitHub/GitLab API token; Bitbucket account
   email and API token)
3. If you don't want to use any hosting - remove it from config

### tokens
How to get token from each repository?   
**TODO** to describe it

### status
Now project is in development.

* [x] get info from repository (list of repos and urls)
* [ ] get repo from every hosting 
* [ ] synchronizing repos from hosting to another

### supported hosting
* Github
* Gitlab
* Bitbucket

### CLI

Credentials can be stored in the OS keychain with `rcopy keychain set --provider <github|gitlab|bitbucket>`.
See [Keychain](docs/keychain.md) for status and remove commands.

Now and then all instruction guess current workinging directory is root of project
Any calling of CLI has format `./cmd/run.sh --command <command> [anoter argms]`
`Command` parameter set action for rcopy. Below you can see list of supported commands 

### Info
Command by default (if command parameter is omitted, command info will be used by default).
Info show brief information about repository. Now it is a name and url for cloning by http or ssh for every repository
There are two diffrent kind of calling command:
- get all repository from every hosting
- get all repository from any choosed hosting
- 
#### Get all repository from every hosting 
Sample: `./cmd/run.sh --provider all --clone-type` all 

#### Get all repository from any choosed hosting
Sample: `./cmd/run.sh --provider bitbucket --clone-type ssh`

### Installation

Run `make install` to install the CLI at `~/.local/bin/rcopy`.
