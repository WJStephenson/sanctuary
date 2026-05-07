package adopter

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type DiscoveredRepo struct {
	Path   string `json:"path"`
	Name   string `json:"name"`
	IsBare bool   `json:"isBare"`
}

func DiscoverGitRepos(root string) ([]DiscoveredRepo, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(absRoot)
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		return nil, fs.ErrInvalid
	}

	var out []DiscoveredRepo
	seen := make(map[string]struct{})
	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() {
			return nil
		}
		if _, ok := seen[path]; ok {
			return filepath.SkipDir
		}
		if isBareRepositoryRoot(path) {
			seen[path] = struct{}{}
			out = append(out, DiscoveredRepo{
				Path:   path,
				Name:   filepath.Base(path),
				IsBare: true,
			})
			return filepath.SkipDir
		}
		if d.Name() != ".git" {
			return nil
		}
		parent := filepath.Dir(path)
		gitPath := path
		gitFi, statErr := os.Stat(gitPath)
		if statErr != nil || !gitFi.IsDir() {
			return nil
		}
		headPath := filepath.Join(gitPath, "HEAD")
		if _, err := os.Stat(headPath); err != nil {
			return nil
		}
		if _, ok := seen[parent]; ok {
			return filepath.SkipDir
		}
		seen[parent] = struct{}{}
		isBare := readBareFromConfig(filepath.Join(gitPath, "config"))
		out = append(out, DiscoveredRepo{
			Path:   parent,
			Name:   filepath.Base(parent),
			IsBare: isBare,
		})
		return filepath.SkipDir
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func isBareRepositoryRoot(path string) bool {
	base := filepath.Base(path)
	if base == ".git" {
		return false
	}
	head := filepath.Join(path, "HEAD")
	if _, err := os.Stat(head); err != nil {
		return false
	}
	refs := filepath.Join(path, "refs")
	objDir := filepath.Join(path, "objects")
	st1, err1 := os.Stat(refs)
	st2, err2 := os.Stat(objDir)
	if err1 != nil || err2 != nil || !st1.IsDir() || !st2.IsDir() {
		return false
	}
	if fi, err := os.Stat(filepath.Join(path, ".git")); err == nil && fi.IsDir() {
		return false
	}
	if readBareFromConfig(filepath.Join(path, "config")) {
		return true
	}
	return strings.HasSuffix(filepath.Base(path), ".git")
}

func readBareFromConfig(configPath string) bool {
	b, err := os.ReadFile(configPath)
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, "bare = true") || strings.Contains(s, "bare=true")
}
