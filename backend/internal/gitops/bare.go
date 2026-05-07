package gitops

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-git/v5"
)

func InitBareRepo(dataDir, name string) (string, error) {
	if err := validateRepoName(name); err != nil {
		return "", err
	}
	repoPath := filepath.Join(dataDir, "repos", name+".git")
	if err := os.MkdirAll(filepath.Dir(repoPath), 0o755); err != nil {
		return "", err
	}
	if _, err := os.Stat(repoPath); err == nil {
		return "", fmt.Errorf("repository already exists")
	}
	_, err := git.PlainInit(repoPath, true)
	if err != nil {
		return "", err
	}
	return repoPath, nil
}

func validateRepoName(name string) error {
	if name == "" {
		return fmt.Errorf("name required")
	}
	if strings.ContainsAny(name, `/\:`) || strings.Contains(name, "..") {
		return fmt.Errorf("invalid name")
	}
	if name == "." || name == ".." {
		return fmt.Errorf("invalid name")
	}
	return nil
}
