package main

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

func loginGitLab(token string) error {
	get := func(path string, result any) error {
		_, err := authGet("https://gitlab.com/api/v4"+path, http.Header{"Private-Token": {token}}, result)
		return err
	}
	var user struct {
		CanCreateProject bool `json:"can_create_project"`
	}
	if err := get("/user", &user); err != nil {
		return fmt.Errorf("GitLab authentication failed: %w", err)
	}
	fmt.Println("GitLab authentication successful")
	fmt.Println()
	var details struct {
		Scopes    []string
		ExpiresAt string `json:"expires_at"`
	}
	if err := get("/personal_access_tokens/self", &details); err != nil {
		details.Scopes = nil
		details.ExpiresAt = ""
	} else if len(details.Scopes) > 0 {
		fmt.Println("Granted scopes:", strings.Join(details.Scopes, ", "))
		fmt.Println()
	}
	fmt.Println("Token expires:", tokenExpiration(details.ExpiresAt, time.DateOnly, time.Now()))
	fmt.Println()
	api := slices.Contains(details.Scopes, "api")
	create := ""
	if !api {
		create = "api scope not confirmed"
	} else if !user.CanCreateProject {
		create = "personal project creation not confirmed"
	}

	var projects []struct {
		ID        int
		Path      string `json:"path_with_namespace"`
		Branch    string `json:"default_branch"`
		Namespace struct{ Kind string }
	}
	list := ""
	read, write := "no personal repository to check", "no personal repository to check"
	if err := get("/projects?membership=true&owned=true&archived=false&order_by=last_activity_at&per_page=100", &projects); err != nil {
		list = err.Error()
		read, write = "repository list unavailable", "repository list unavailable"
	} else {
		for _, project := range projects {
			if project.Namespace.Kind != "user" || project.Branch == "" {
				continue
			}
			fmt.Printf("Repository: %s (%s)\n", project.Path, project.Branch)
			path := fmt.Sprintf("/projects/%d/repository/", project.ID)
			read = ""
			if err := get(path+"tree?per_page=1&ref="+url.QueryEscape(project.Branch), nil); err != nil {
				read = err.Error()
			}
			write = "write scope not confirmed"
			if api || slices.Contains(details.Scopes, "write_repository") {
				var branch struct {
					CanPush bool `json:"can_push"`
				}
				write = "branch push access not confirmed"
				if err := get(path+"branches/"+url.PathEscape(project.Branch), &branch); err != nil {
					write = err.Error()
				} else if branch.CanPush {
					write = ""
				}
			}
			break
		}
	}
	printPermissions(
		permission{"read_api", list},
		permission{"read_repository", read},
		permission{"write_repository", write},
		permission{"api", create},
	)
	return nil
}
