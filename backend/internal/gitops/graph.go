package gitops

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/storer"
)

type GraphCommit struct {
	Hash     string   `json:"hash"`
	Parents  []string `json:"parents"`
	Message  string   `json:"message"`
	Author   string   `json:"author"`
	When     time.Time `json:"when"`
}

func GraphCommits(repoPath string, limit int) ([]GraphCommit, error) {
	if limit <= 0 {
		limit = 200
	}
	abs, err := filepath.Abs(repoPath)
	if err != nil {
		return nil, err
	}
	r, err := git.PlainOpen(abs)
	if err != nil {
		return nil, err
	}
	ref, err := r.Head()
	if err != nil {
		return nil, err
	}
	cIter, err := r.Log(&git.LogOptions{From: ref.Hash()})
	if err != nil {
		return nil, err
	}
	defer cIter.Close()
	var out []GraphCommit
	err = cIter.ForEach(func(c *object.Commit) error {
		if len(out) >= limit {
			return storer.ErrStop
		}
		var parents []string
		for _, p := range c.ParentHashes {
			parents = append(parents, p.String())
		}
		out = append(out, GraphCommit{
			Hash:    c.Hash.String(),
			Parents: parents,
			Message: strings.TrimSpace(c.Message),
			Author:  fmt.Sprintf("%s <%s>", c.Author.Name, c.Author.Email),
			When:    c.Author.When,
		})
		return nil
	})
	if err != nil && err != storer.ErrStop {
		return nil, err
	}
	return out, nil
}
