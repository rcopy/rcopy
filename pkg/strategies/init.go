package strategies

import (
	"fmt"
	"github.com/rcopy/rcopy/pkg/clients"
	"time"
)

type Init interface {
	Init(name string) (*clients.Repo, error)
}

type InitFactory interface {
	Create(name string, provider clients.RepositoryProvider) (Init, error)
}

var _ Init = &CleanUpAndNew{}
var _ Init = &NewIfNotExists{}

type CleanUpAndNew struct {
	provider clients.RepositoryProvider
}

type NewIfNotExists struct {
	provider clients.RepositoryProvider
}

type InitFactoryImpl string

var InitFactoryInstance = InitFactoryImpl("unknown name for init strategy: '%v'")

var _ InitFactory = &InitFactoryInstance

func (impl *InitFactoryImpl) Create(name string, provider clients.RepositoryProvider) (Init, error) {
	switch name {
	case "cleanup":
		return &CleanUpAndNew{provider: provider}, nil
	case "newif":
		return &NewIfNotExists{provider: provider}, nil
	default:
		return nil, fmt.Errorf("unknown name for init strategy: '%v'", name)
	}
}

func (c CleanUpAndNew) Init(name string) (*clients.Repo, error) {
	exists, _, err := c.provider.ExistsRepo(name)
	if err != nil {
		return nil, fmt.Errorf("cannot check repository: %v exists with error: %v\n",
			exists,
			err)
	}

	if exists {
		err = c.provider.RemoveRepo(name)
		if err != nil {
			return nil, fmt.Errorf("cannot remove repostory: %v with error: %v\n",
				name,
				err,
			)
		}

		for exists, _, err = c.provider.ExistsRepo(name); exists && err != nil; {
			time.Sleep(5 * time.Second)
		}

		if err != nil {
			return nil, fmt.Errorf("cannot check repository: %v exists with error: %v\n",
				exists,
				err)
		}
	}

	newRepo, err := c.provider.CreateRepo(name)
	if err != nil {
		return nil, fmt.Errorf("cannot create repostory: %v with error: %v",
			name,
			err,
		)
	}

	return newRepo, nil
}

func (n NewIfNotExists) Init(name string) (*clients.Repo, error) {
	exists, repo, err := n.provider.ExistsRepo(name)
	if err != nil {
		return nil, fmt.Errorf("cannot check repository: %v exists with error: %v\n",
			exists,
			err)
	}

	if !exists {
		newRepo, err := n.provider.CreateRepo(name)
		if err != nil {
			return nil, fmt.Errorf("cannot create repostory: %v with error: %v",
				name,
				err,
			)
		}
		return newRepo, nil
	}

	return repo, nil
}
