package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type BitBucket struct {
	urlBase       *url.URL
	User          string
	Token         string
	Prototype     string
	name          string
	remoteURLTmpl string
}

type bbRepo struct {
	Next   string  `json:"next"`
	Values []value `json:"values"`
}

type value struct {
	IsPrivate bool   `json:"is_private"`
	Name      string `json:"name"`
	Links     Links  `json:"links"`
}

type Links struct {
	Clone []map[string]string `json:"clone"`
}

type bbReq struct {
	SCM       string `json:"scm"`
	IsPrivate bool   `json:"is_private"`
}

type BitBucketFactory struct {
}

var BB_STATUSES = map[int]bool{200: true, 201: true, 202: true, 204: true}

var bitBucketInstance = BitBucket{
	urlBase: &url.URL{
		Scheme: "https",
		Host:   "api.bitbucket.org",
	},
	name:          "bitbucket",
	remoteURLTmpl: "git@bitbucket.org:%v/%v.git",
}

var BitBucketFactoryInstance = BitBucketFactory{}

var _ RepositoryProvider = &bitBucketInstance
var _ RepositoryProviderFactory = &BitBucketFactoryInstance

func (bb *BitBucket) GetRepos() ([]Repo, error) {
	requestURL := &url.URL{
		Scheme:   bb.urlBase.Scheme,
		Host:     bb.urlBase.Host,
		Path:     fmt.Sprintf("/2.0/repositories/%s", bb.User),
		RawQuery: "pagelen=100",
	}
	allRepos := []value{}
	for requestURL != nil {
		req := &http.Request{
			Method: "GET",
			URL:    requestURL,
			Header: map[string][]string{},
		}
		req.Header.Set("Authorization", "Bearer "+bb.Token)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("execute request: '%v', with error: '%v'", requestURL, err)
		}
		if ok, found := BB_STATUSES[resp.StatusCode]; !ok || !found {
			_ = resp.Body.Close()
			return nil, fmt.Errorf("request: %v executed with error, status: %v", requestURL, resp.StatusCode)
		}

		byteArray, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("cannot read data from response, with error: '%v'", err)
		}
		repo := bbRepo{}
		if err := json.Unmarshal(byteArray, &repo); err != nil {
			return nil, fmt.Errorf("cannot unmarshal: '%v', with error: '%v'", string(byteArray), err)
		}
		allRepos = append(allRepos, repo.Values...)
		if repo.Next == "" {
			break
		}
		nextURL, err := url.Parse(repo.Next)
		if err != nil {
			return nil, fmt.Errorf("cannot parse next page URL %q: %w", repo.Next, err)
		}
		if !nextURL.IsAbs() {
			nextURL = requestURL.ResolveReference(nextURL)
		}
		requestURL = nextURL
	}

	return convertBBRepos(allRepos, bb.Prototype), nil
}

func (bb *BitBucket) CreateRepo(name string) (*Repo, error) {
	url := &url.URL{
		Scheme: bb.urlBase.Scheme,
		Host:   bb.urlBase.Host,
		Path:   fmt.Sprintf("/2.0/repositories/%v/%v", bb.User, name),
	}

	fmt.Printf("create repo url: '%v'\n", url.String())
	bbReq := &bbReq{
		SCM:       "git",
		IsPrivate: true,
	}

	body, err := json.Marshal(bbReq)

	req := &http.Request{
		Method: "POST",
		URL:    url,
		Header: map[string][]string{
			"Content-Type": {"application/json"},
		},
		Body: io.NopCloser(bytes.NewReader(body)),
	}

	req.Header.Set("Authorization", "Bearer "+bb.Token)

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("execute request: '%v', with error: '%v'", url, err)
	}

	if ok, found := BB_STATUSES[resp.StatusCode]; !ok || !found {
		return nil, fmt.Errorf("request: %v executed with error, status: %v", url, resp.StatusCode)
	}

	repo := value{}
	var byteArray []byte

	byteArray, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read data from response, with error: '%v'", err)
	}

	err = json.Unmarshal(byteArray, &repo)
	if err != nil {
		return nil, fmt.Errorf("cannot unmarshal: '%v', with error: '%v'", string(byteArray), err)
	}

	if !repo.IsPrivate {
		return nil, fmt.Errorf("provider did not confirm private visibility for repository %q", name)
	}

	return convertBBRepo(repo, bb.Prototype), nil
}

func (bb *BitBucket) RemoveRepo(name string) error {
	url := &url.URL{
		Scheme: bb.urlBase.Scheme,
		Host:   bb.urlBase.Host,
		Path:   fmt.Sprintf("/2.0/repositories/%v/%v", bb.User, name),
	}

	fmt.Printf("remove repo url: '%v'\n", url.String())
	req := &http.Request{
		Method: "DELETE",
		URL:    url,
		Header: map[string][]string{},
	}

	req.Header.Set("Authorization", "Bearer "+bb.Token)

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return fmt.Errorf("execute request: '%v', with error: '%v'", url, err)
	}

	if ok, found := BB_STATUSES[resp.StatusCode]; !ok || !found {
		return fmt.Errorf("request: %v executed with error, status: %v", url, resp.StatusCode)
	}

	return nil
}

func (bb *BitBucket) ExistsRepo(name string) (bool, *Repo, error) {
	return baseExistsRepo(bb, name)
}

func (bb *BitBucket) Name() string {
	return bb.name
}

func (bb *BitBucket) RemoteURL(name string) string {
	return fmt.Sprintf(bb.remoteURLTmpl, bb.User, name)
}

func convertBBRepos(values []value, prototype string) []Repo {
	result := make([]Repo, len(values))

	for i, value := range values {
		result[i] = *convertBBRepo(value, prototype)
	}

	return result
}

func convertBBRepo(value value, prototype string) *Repo {
	var scheme string

	switch prototype {
	case "http":
		scheme = "https"
	case "ssh":
		scheme = "ssh"
	}

	return &Repo{
		Name:     value.Name,
		CloneURL: chooseURLByScheme(value.Links.Clone, scheme)["href"],
	}
}

func chooseURLByScheme(urls []map[string]string, scheme string) map[string]string {
	for _, URL := range urls {
		if URL["name"] == scheme {
			return URL
		}
	}

	return map[string]string{}
}

func (bbf *BitBucketFactory) Create(
	user, token, prototype string) RepositoryProvider {
	bitBucketInstance.User = user
	bitBucketInstance.Token = token
	bitBucketInstance.Prototype = prototype

	return &bitBucketInstance
}
