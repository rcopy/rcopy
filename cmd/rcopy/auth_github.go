package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func githubGet(token, path string, result any) (http.Header, error) {
	return authGet("https://api.github.com"+path, http.Header{"Authorization": {"Bearer " + token}, "Accept": {"application/vnd.github+json"}}, result)
}

func loginGitHub(token string) error {
	headers, err := githubGet(token, "/user", nil)
	if err != nil {
		return fmt.Errorf("GitHub authentication failed: %w", err)
	}
	fmt.Println("GitHub authentication successful")
	fmt.Println()
	scopes := headers.Get("X-OAuth-Scopes")
	grantReason := "private repository scope not confirmed"
	if hasScope(scopes, "repo") {
		grantReason = ""
	}
	if scopes != "" {
		fmt.Println("Granted scopes:", scopes)
		fmt.Println()
	}
	fmt.Println("Token expires:", tokenExpiration(headers.Get("GitHub-Authentication-Token-Expiration"), time.DateTime+" UTC", time.Now()))
	fmt.Println()
	listScope, readScope, writeScope, createScope := "repo", "repo", "repo", "repo"
	if strings.HasPrefix(token, "github_pat_") {
		listScope, readScope, writeScope, createScope = "Metadata (read)", "Contents (read)", "Contents (write)", "Repository creation (write)"
		grantReason = "fine-grained grant not confirmed"
	}

	var repos []struct {
		FullName    string `json:"full_name"`
		Branch      string `json:"default_branch"`
		Archived    bool
		Disabled    bool
		Permissions struct{ Push bool }
	}
	_, listErr := githubGet(token, "/user/repos?affiliation=owner&sort=pushed&per_page=100", &repos)
	listReason := ""
	readReason, writeReason := "no active personal repository to check", "no active personal repository to check"
	if listErr != nil {
		listReason = listErr.Error()
		readReason, writeReason = "repository list unavailable", "repository list unavailable"
	} else {
		for _, repo := range repos {
			if repo.Archived || repo.Disabled || repo.FullName == "" || repo.Branch == "" {
				continue
			}
			fmt.Printf("Repository: %s (%s)\n", repo.FullName, repo.Branch)
			readReason = ""
			if _, err := githubGet(token, "/repos/"+repo.FullName+"/contents/?ref="+url.QueryEscape(repo.Branch), nil); err != nil {
				readReason = err.Error()
			}
			writeReason = grantReason
			if !repo.Permissions.Push {
				writeReason = "push access not confirmed"
			}
			break
		}
	}

	printPermissions(
		permission{listScope, listReason},
		permission{readScope, readReason},
		permission{writeScope, writeReason},
		permission{createScope, grantReason},
	)
	return nil
}
