package strategies

import (
	"fmt"
	"github.com/rcopy/rcopy/pkg/clients"
	"reflect"
	"strings"
	"testing"
)

type MockProvider struct {
	getRepos      func(*MockProvider) ([]clients.Repo, error)
	getReposCnt   int
	createRepo    func(*MockProvider, string) (*clients.Repo, error)
	createRepoCnt int
	removeRepo    func(*MockProvider, string) error
	removeRepoCnt int
	existsRepo    func(*MockProvider, string) (bool, *clients.Repo, error)
	existsRepoCnt int
	name          func(*MockProvider) string
	nameCnt       int
	remoteURL     func(*MockProvider, string) string
	remoteURLCnt  int
}

func (p *MockProvider) GetRepos() ([]clients.Repo, error) {
	p.getReposCnt++
	return p.getRepos(p)
}

func (p *MockProvider) CreateRepo(name string) (*clients.Repo, error) {
	p.createRepoCnt++
	return p.createRepo(p, name)
}

func (p *MockProvider) RemoveRepo(name string) error {
	p.removeRepoCnt++
	return p.removeRepo(p, name)
}

func (p *MockProvider) ExistsRepo(name string) (bool, *clients.Repo, error) {
	p.existsRepoCnt++
	return p.existsRepo(p, name)
}

func (p *MockProvider) Name() string {
	p.nameCnt++
	return p.name(p)
}

func (p *MockProvider) RemoteURL(name string) string {
	p.remoteURLCnt++
	return p.remoteURL(p, name)
}

func TestFactoryImpl(t *testing.T) {
	init, err := InitFactoryInstance.Create("cleanup", nil)
	if err != nil {
		t.Fatal("cleanup init strategies must be created")
	}

	cleanUpAndNew := strings.Split(reflect.TypeOf(init).String(), ".")[1]
	if cleanUpAndNew != "CleanUpAndNew" {
		t.Fatalf("expect that create CleanUpAndNew, but created: '%v'", cleanUpAndNew)
	}

	init, err = InitFactoryInstance.Create("newif", nil)
	if err != nil {
		t.Fatal("newif init strategies must be created")
	}

	newIfNotExists := strings.Split(reflect.TypeOf(init).String(), ".")[1]
	if newIfNotExists != "NewIfNotExists" {
		t.Fatalf("expect that create NewIfNotExists, but created: '%v'", newIfNotExists)
	}
}

func TestCleanUPExists(t *testing.T) {
	repo := clients.Repo{
		Name:     "repo",
		CloneURL: "https://repo.com",
	}

	provider := &MockProvider{
		getRepos: func(p *MockProvider) ([]clients.Repo, error) {
			return []clients.Repo{repo}, nil
		},
		existsRepo: func(p *MockProvider, name string) (bool, *clients.Repo, error) {
			if name == "repo" && p.existsRepoCnt == 1 {
				return true, &repo, nil
			}
			return false, nil, nil
		},
		createRepo: func(p *MockProvider, name string) (*clients.Repo, error) {
			if name == "repo" && p.createRepoCnt == 1 {
				return &clients.Repo{
					Name:     "newRepo",
					CloneURL: "https://newrepo.com",
				}, nil
			}
			return &clients.Repo{
				Name:     name,
				CloneURL: fmt.Sprintf("https://%v.com", name),
			}, nil
		},
		removeRepo: func(p *MockProvider, name string) error {
			if name == "repo" && p.removeRepoCnt == 1 {
				return nil
			}
			return fmt.Errorf("cannot remove repo: %v", name)
		},
	}

	init, err := InitFactoryInstance.Create("cleanup", provider)
	if err != nil {
		t.Fatal("cleanup init strategies must be created")
	}

	newRepo, err := init.Init("repo")
	if err != nil {
		t.Fatal("cannot create init")
	}

	if provider.createRepoCnt != 1 {
		t.Fatalf("expected createRepoCnt '1', but actual: %v", provider.createRepoCnt)
	}

	if provider.existsRepoCnt != 2 {
		t.Fatalf("expected existsRepoCnt '1', but actual: %v", provider.existsRepoCnt)
	}

	if provider.removeRepoCnt != 1 {
		t.Fatalf("expected removeRepoCnt '1', but actual: %v", provider.removeRepoCnt)
	}

	if newRepo.Name != "newRepo" {
		t.Fatalf("expected repository name 'newRepo', but actual: %v", newRepo.Name)
	}

	if newRepo.CloneURL != "https://newrepo.com" {
		t.Fatalf("expected repository cloneURL 'https://newrepo.com', but actual: %v",
			newRepo.CloneURL)
	}
}

func TestCleanUPNotExists(t *testing.T) {
	repo := clients.Repo{
		Name:     "repo",
		CloneURL: "https://repo.com",
	}

	provider := &MockProvider{
		getRepos: func(p *MockProvider) ([]clients.Repo, error) {
			return []clients.Repo{repo}, nil
		},
		existsRepo: func(p *MockProvider, name string) (bool, *clients.Repo, error) {
			return false, nil, nil
		},
		createRepo: func(p *MockProvider, name string) (*clients.Repo, error) {
			if name != "repo" {
				return &clients.Repo{
					Name:     name,
					CloneURL: fmt.Sprintf("https://%v.com", name),
				}, nil
			} else if p.createRepoCnt == 1 {
				return &clients.Repo{
					Name:     "newRepo",
					CloneURL: "https://newrepo.com",
				}, nil
			} else {
				return nil, fmt.Errorf("repository already exists")
			}
		},
	}

	init, err := InitFactoryInstance.Create("cleanup", provider)
	if err != nil {
		t.Fatal("cleanup init strategies must be created")
	}

	newRepo, err := init.Init("repo")
	if err != nil {
		t.Fatal("cannot create init")
	}

	if provider.createRepoCnt != 1 {
		t.Fatalf("expected createRepoCnt '1', but actual: %v", provider.createRepoCnt)
	}

	if provider.existsRepoCnt != 1 {
		t.Fatalf("expected existsRepoCnt '1', but actual: %v", provider.existsRepoCnt)
	}

	if provider.removeRepoCnt != 0 {
		t.Fatalf("expected removeRepoCnt '0', but actual: %v", provider.removeRepoCnt)
	}

	if newRepo.Name != "newRepo" {
		t.Fatalf("expected repository name 'newRepo', but actual: %v", newRepo.Name)
	}

	if newRepo.CloneURL != "https://newrepo.com" {
		t.Fatalf("expected repository cloneURL 'https://newrepo.com', but actual: %v",
			newRepo.CloneURL)
	}
}

func TestNewIfExists(t *testing.T) {
	repo := clients.Repo{
		Name:     "repo",
		CloneURL: "https://repo.com",
	}

	provider := &MockProvider{
		getRepos: func(p *MockProvider) ([]clients.Repo, error) {
			return []clients.Repo{repo}, nil
		},
		existsRepo: func(p *MockProvider, name string) (bool, *clients.Repo, error) {
			if name != "repo" {
				return false, nil, nil
			} else if p.existsRepoCnt == 1 {
				return true, &repo, nil
			} else {
				return false, nil, nil
			}
		},
	}

	init, err := InitFactoryInstance.Create("newif", provider)
	if err != nil {
		t.Fatal("cleanup init strategies must be created")
	}

	newRepo, err := init.Init("repo")
	if err != nil {
		t.Fatal("cannot create init")
	}

	if provider.createRepoCnt != 0 {
		t.Fatalf("expected createRepoCnt '0', but actual: %v", provider.createRepoCnt)
	}

	if provider.existsRepoCnt != 1 {
		t.Fatalf("expected existsRepoCnt '1', but actual: %v", provider.existsRepoCnt)
	}

	if provider.removeRepoCnt != 0 {
		t.Fatalf("expected removeRepoCnt '0', but actual: %v", provider.removeRepoCnt)
	}

	if newRepo.Name != "repo" {
		t.Fatalf("expected repository name 'repo', but actual: %v", newRepo.Name)
	}

	if newRepo.CloneURL != "https://repo.com" {
		t.Fatalf("expected repository cloneURL 'https://repo.com', but actual: %v",
			newRepo.CloneURL)
	}
}

func TestNewIfNotExists(t *testing.T) {
	repo := clients.Repo{
		Name:     "repo",
		CloneURL: "https://repo.com",
	}

	provider := &MockProvider{
		getRepos: func(p *MockProvider) ([]clients.Repo, error) {
			return []clients.Repo{repo}, nil
		},
		existsRepo: func(p *MockProvider, name string) (bool, *clients.Repo, error) {
			return false, nil, nil
		},
		createRepo: func(p *MockProvider, name string) (*clients.Repo, error) {
			if name == "repo" {
				return &clients.Repo{
						Name:     "newRepo",
						CloneURL: "https://newrepo.com",
					},
					nil
			}
			return &clients.Repo{
				Name:     name,
				CloneURL: fmt.Sprintf("https://%v.com", name),
			}, nil

		},
	}

	init, err := InitFactoryInstance.Create("newif", provider)
	if err != nil {
		t.Fatal("cleanup init strategies must be created")
	}

	newRepo, err := init.Init("repo")
	if err != nil {
		t.Fatal("cannot create init")
	}

	if provider.createRepoCnt != 1 {
		t.Fatalf("expected createRepoCnt '1', but actual: %v", provider.createRepoCnt)
	}

	if provider.existsRepoCnt != 1 {
		t.Fatalf("expected existsRepoCnt '1', but actual: %v", provider.existsRepoCnt)
	}

	if provider.removeRepoCnt != 0 {
		t.Fatalf("expected removeRepoCnt '0', but actual: %v", provider.removeRepoCnt)
	}

	if newRepo.Name != "newRepo" {
		t.Fatalf("expected repository name 'newRepo', but actual: %v", newRepo.Name)
	}

	if newRepo.CloneURL != "https://newrepo.com" {
		t.Fatalf("expected repository cloneURL 'https://newrepo.com', but actual: %v",
			newRepo.CloneURL)
	}
}
