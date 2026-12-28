package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Print(Help())
		return
	}
	if os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Print(Help())
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "keychain" {
		if err := runKeychain(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "workspace" {
		if err := runWorkspace(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "auth" {
		if err := runAuth(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "sync" {
		if err := runSync(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "list" {
		if err := runList(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Fprintf(os.Stderr, "unknown command %q; use keychain, auth, workspace, list, or sync\n", os.Args[1])
	os.Exit(2)
}

func Help() string {
	return `rcopy backs up the default branch of each Git repository you select
by creating and updating mirrors on GitHub, GitLab, and Bitbucket Cloud.

Usage:
  rcopy <command> [options]

Commands:
  keychain <set|status|remove> --provider <github|gitlab|bitbucket>
                                            Manage provider credentials

  auth login --provider <github|gitlab|bitbucket>
                                            Check provider credentials

  workspace init                            Initialize the current directory for providers with stored credentials

  list [--provider <github|gitlab|bitbucket>] [--format <text|json>] [--default-target <provider>]... [--output <file>]
                                            List repositories and optionally export a YAML sync configuration

  sync --provider <github|gitlab|bitbucket> [--config <file>] [--dry-run | [--yes] [--verbose]]
                                            Update mirrors for one source provider from the workspace root
`
}
