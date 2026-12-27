package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

func githubGet(token, path string, result any) (http.Header, error) {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com"+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request to GitHub failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return nil, fmt.Errorf("invalid GitHub response: %w", err)
		}
	}
	return resp.Header, nil
}

func loginGitHub(token string) error {
	headers, err := githubGet(token, "/user", nil)
	if err != nil {
		return fmt.Errorf("GitHub authentication failed: %w", err)
	}
	fmt.Println("GitHub authentication successful")
	scopes := headers.Get("X-OAuth-Scopes")
	grantReason := "private repository scope not confirmed"
	for scope := range strings.SplitSeq(scopes, ",") {
		if strings.TrimSpace(scope) == "repo" {
			grantReason = ""
			break
		}
	}
	if scopes != "" {
		fmt.Println("Granted scopes:", scopes)
	}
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

	fmt.Printf("%-22s %-7s %s\n", "Capability", "Result", "Required scope or permission")
	ready := "YES"
	printCheck := func(name, scope, reason string) {
		result := "YES"
		if reason != "" {
			result, ready = "NO", "NO"
			scope += " — " + reason
		}
		fmt.Printf("%-22s %-7s %s\n", name, result, scope)
	}
	printCheck("List repositories", listScope, listReason)
	printCheck("Read repository", readScope, readReason)
	printCheck("Write to repository", writeScope, writeReason)
	printCheck("Create repository", createScope, grantReason)
	fmt.Println("Token ready:", ready)
	return nil
}
