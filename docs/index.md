# rcopy documentation

`rcopy` backs up the default branch of a Git repository to one or more
mirrors on GitHub, GitLab, or Bitbucket Cloud. Make changes in the source repository
and run [sync](sync.md) to update the replicas. For organization and group sources,
see the [workspace configuration](workspace.md#configuration-and-repository-selection).

## Table of contents

- [Installation and setup](../README.md#installation)
- [CLI commands](cli.md)
  - [Credentials and authentication](cli.md#credentials-and-authentication)
  - [Initialize a workspace](cli.md#initialize-a-workspace)
  - [Repository listing and YAML export](cli.md#repository-commands)
  - [Preview synchronization](cli.md#preview-synchronization)
  - [Synchronize repositories](cli.md#synchronize-repositories)
- [OS keychain](keychain.md)
- [Token validation and expiration](authentication.md)
  - [Bitbucket expiration limitations](authentication.md#bitbucket-cloud-expiration-lookup)
  - [Repository permission checks](permissions.md)
  - [Required scopes by provider](permissions.md#scope-information)
- [Workspace initialization](workspace.md)
  - [Configuration and repository selection](workspace.md#configuration-and-repository-selection)
- [Workspace synchronization](sync.md)
  - [Preview and execution](sync.md#preview-and-execution)
  - [Git remotes](sync.md#git-remotes)
  - [Naming mirrored repositories](mirrors.md)
  - [Later considerations](sync.md#later-considerations)
