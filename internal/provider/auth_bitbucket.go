package provider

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

func loginBitbucket(workspace, token string) (Report, error) {
	var report Report
	get := func(path string, result any) (http.Header, error) {
		return authGet("https://api.bitbucket.org/2.0"+path, http.Header{"Authorization": {"Bearer " + token}, "Accept": {"application/json"}}, result)
	}
	path := "/repositories/" + url.PathEscape(workspace)
	var repos bitbucketRepositories
	headers, err := get(path+"?pagelen=100&sort=-updated_on", &repos)
	if err != nil {
		return Report{}, fmt.Errorf("Bitbucket authentication failed: %w", err)
	}
	scopes := headers.Get("X-OAuth-Scopes")
	report.Scopes = scopes
	report.Expiration = "unavailable"
	readScope, writeScope, adminScope := "repository", "repository:write", "repository:admin"
	if strings.Contains(scopes, ":bitbucket") {
		readScope, writeScope, adminScope = "read:repository:bitbucket", "write:repository:bitbucket", "admin:repository:bitbucket"
	}
	read, write := "no repository to check", "no repository to check"
	for _, repo := range repos.Values {
		branch := repo.Mainbranch.Name
		if branch == "" || repo.Slug == "" {
			continue
		}
		report.Repository = fmt.Sprintf("%s/%s (%s)", workspace, repo.Slug, branch)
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
		create = ""
	}
	report.List = Permission{readScope, ""}
	report.Read = Permission{readScope, read}
	report.Write = Permission{writeScope, write}
	report.Create = Permission{adminScope, create}
	return report, nil
}
