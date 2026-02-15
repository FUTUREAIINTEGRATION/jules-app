package github

import (
	"context"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/google/go-github/v48/github"
	"golang.org/x/oauth2"
)

// Client is a GitHub client.	ype Client struct {
	*github.Client
}

// NewClient creates a new GitHub client.
func NewClient(ctx context.Context, token string) *Client {
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)

	return &Client{github.NewClient(tc)}
}

// CloneRepository clones a repository into an in-memory filesystem.
func CloneRepository(repoURL string) (git.Repository, *memfs.Memory, error) {
	storer := memory.NewStorage()
	fs := memfs.New()

	_, err := git.Clone(storer, fs, &git.CloneOptions{
		URL:   repoURL,
		Depth: 1,
	})
	if err != nil {
		return nil, nil, err
	}

	return nil, fs, nil
}
