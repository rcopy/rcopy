package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type bitbucketRepositories struct {
	Values []struct {
		Slug       string
		Mainbranch struct{ Name string }
	}
}

func loginBitbucket(workspace, token string) error {
	get := func(path string, result any) (http.Header, error) {
		return authGet("https://api.bitbucket.org/2.0"+path, http.Header{"Authorization": {"Bearer " + token}, "Accept": {"application/json"}}, result)
	}
	path := "/repositories/" + url.PathEscape(workspace)
	var repos bitbucketRepositories
	headers, err := get(path+"?pagelen=100&sort=-updated_on", &repos)
	if err != nil {
		return fmt.Errorf("Bitbucket authentication failed: %w", err)
	}
	fmt.Println("Bitbucket authentication successful")
	fmt.Println()
	scopes := headers.Get("X-OAuth-Scopes")
	if scopes != "" {
		fmt.Println("Granted scopes:", scopes)
	}
	readScope, writeScope, adminScope := "repository", "repository:write", "repository:admin"
	apiToken := strings.Contains(scopes, ":bitbucket")
	if apiToken {
		readScope, writeScope, adminScope = "read:repository:bitbucket", "write:repository:bitbucket", "admin:repository:bitbucket"
	}
	read, write := "no repository to check", "no repository to check"
	for _, repo := range repos.Values {
		branch := repo.Mainbranch.Name
		if branch == "" || repo.Slug == "" {
			continue
		}
		fmt.Printf("Repository: %s/%s (%s)\n", workspace, repo.Slug, branch)
		read = ""
		if _, err := get(path+"/"+url.PathEscape(repo.Slug)+"/src/"+url.PathEscape(branch)+"/", nil); err != nil {
			read = err.Error()
		}
		write = "write scope not confirmed"
		if hasScope(scopes, writeScope) {
			var writable bitbucketRepositories
			write = "contributor access not confirmed"
			query := url.Values{"role": {"contributor"}, "q": {fmt.Sprintf("slug=%q", repo.Slug)}}
			if _, err := get(path+"?"+query.Encode(), &writable); err != nil {
				write = err.Error()
			} else if len(writable.Values) > 0 && writable.Values[0].Slug == repo.Slug {
				write = ""
			}
		}
		break
	}
	create := "admin scope not confirmed"
	if hasScope(scopes, adminScope) {
		var membership struct{ Permission string }
		create = "workspace creation rights not confirmed"
		if _, err := get("/user/workspaces/"+url.PathEscape(workspace)+"/permission", &membership); err != nil {
			create = "workspace permission check failed: " + err.Error()
			if apiToken && !hasScope(scopes, "read:workspace:bitbucket") {
				create += " (check requires read:workspace:bitbucket)"
			}
		} else if membership.Permission == "owner" {
			create = ""
		}
	}
	printPermissions(
		permission{readScope, ""},
		permission{readScope, read},
		permission{writeScope, write},
		permission{adminScope, create},
	)
	return nil
}
