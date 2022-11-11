package clients

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
)

type BitBucket struct {
	URL           *url.URL
	User          string
	Token         string
	CloneType     string
	name          string
	remoteURLTmpl string
}

type bbRepo struct {
	Values []value `json:"values"`
}

type value struct {
	Name  string `json:"name"`
	Links Links  `json:"links"`
}

type Links struct {
	Clone []map[string]string `json:"clone"`
}

type BitBucketFactory struct {
}

var bitBucketInstance = BitBucket{
	URL: &url.URL{
		Scheme:   "https",
		Host:     "api.bitbucket.org",
		Path:     "/2.0/repositories",
		RawQuery: "role=owner",
	},
	name:          "bitbucket",
	remoteURLTmpl: "git@bitbucket.org:%v/%v.git",
}

var BitBucketFactoryInstance = BitBucketFactory{}

var _ RepositoryProvider = &bitBucketInstance
var _ RepositoryProviderFactory = &BitBucketFactoryInstance

func (bb *BitBucket) GetRepos() ([]Repo, error) {
	fmt.Printf("repos url: '%v'\n", bb.URL.String())
	req := &http.Request{
		Method: "GET",
		URL:    bb.URL,
		Header: map[string][]string{},
	}

	req.SetBasicAuth(bb.User, bb.Token)

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("execute request: '%v', with error: '%v'", req, err)
	}
	repo := bbRepo{}
	var bytes []byte

	bytes, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read data from response, with error: '%v'", err)
	}

	err = json.Unmarshal(bytes, &repo)
	if err != nil {
		return nil, fmt.Errorf("cannot unmarshal: '%v', with error: '%v'", string(bytes), err)
	}

	return convertBBRepos(repo.Values, bb.CloneType), nil
}

func (bb *BitBucket) Name() string {
	return bb.name
}

func (bb *BitBucket) RemoteURL(name string) string {
	return fmt.Sprintf(bb.remoteURLTmpl, bb.User, name)
}

func convertBBRepos(values []value, cloneType string) []Repo {
	result := make([]Repo, len(values))

	for i, value := range values {
		result[i] = convertBBRepo(value, cloneType)
	}

	return result
}

func convertBBRepo(value value, cloneType string) Repo {
	var scheme string

	switch cloneType {
	case "http":
		scheme = "https"
	case "ssh":
		scheme = "ssh"
	}

	return Repo{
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
	user, token, cloneType string) RepositoryProvider {

	bitBucketInstance.User = user
	bitBucketInstance.Token = token
	bitBucketInstance.CloneType = cloneType

	return &bitBucketInstance
}
