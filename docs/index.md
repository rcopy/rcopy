# rcopy documentation

`rcopy` helps you copy personal Git repositories between GitHub, GitLab, and
Bitbucket Cloud. Organization and group repositories are outside the current scope.

## Table of contents

- [Installation and setup](../README.md#installation)
- [CLI commands](cli.md)
  - [Credentials and authentication](cli.md#credentials-and-authentication)
  - [Repository listing and YAML export](cli.md#repository-commands)
- [OS keychain](keychain.md)
- [Token validation and expiration](authentication.md)
  - [Bitbucket expiration limitations](authentication.md#bitbucket-cloud-expiration-lookup)
  - [Repository permission checks](permissions.md)
  - [Required scopes by provider](permissions.md#scope-information)
- [Workspace initialization](workspace.md)
  - [Configuration and repository selection](workspace.md#configuration-and-repository-selection)
- [Current sync behavior and warnings](../README.md#sync)
- [Planned workspace synchronization](sync.md)
  - [Preview and execution](sync.md#preview-and-execution)
  - [Naming mirrored repositories](mirrors.md)
  - [Later considerations](sync.md#later-considerations)
