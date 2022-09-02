## rcopy
rcopy is a command line tool for synchronizing git repositories in diffrent hostings.
You can choose main hosting for each repository.
After run tool repository from main hosting duplicated to another

### local start
1. Create `.secret` file in root of project (see `.secret_template`)
2. Set username and token for each cloud
3. If you don't want to use any hosting - remove it from config

### tokens
How to get token from each repository?   
**TODO** to describe it

### status
Now project in development.

* [x] get info from repository (list of repos and urls)
* [ ] get repo from every hosting 
* [ ] synchronizing repos from hosting to another

### supported hosting
* Github
* Gitlab
* Bitbucket

