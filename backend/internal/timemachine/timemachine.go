package timemachine

import (
	"time"

	"github.com/sanctuary/sanctuary/backend/internal/gitops"
	"github.com/sanctuary/sanctuary/backend/internal/store"
)

type RepoDay struct {
	RepoID  int64                  `json:"repoId"`
	Path    string                 `json:"path"`
	Name    string                 `json:"name"`
	Commits []gitops.CommitSummary `json:"commits"`
}

func Snapshot(st *store.Store, day string) ([]RepoDay, error) {
	if _, err := time.Parse("2006-01-02", day); err != nil {
		return nil, err
	}
	repos, err := st.ListRepositories()
	if err != nil {
		return nil, err
	}
	var out []RepoDay
	for _, r := range repos {
		all, err := gitops.LogCommits(r.Path, 8000)
		if err != nil {
			continue
		}
		var dayCommits []gitops.CommitSummary
		for _, c := range all {
			if c.When.UTC().Format("2006-01-02") == day {
				dayCommits = append(dayCommits, c)
			}
		}
		if len(dayCommits) == 0 {
			continue
		}
		out = append(out, RepoDay{
			RepoID:  r.ID,
			Path:    r.Path,
			Name:    r.Name,
			Commits: dayCommits,
		})
	}
	return out, nil
}
