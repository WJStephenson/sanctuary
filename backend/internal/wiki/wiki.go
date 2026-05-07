package wiki

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var slugRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9\-]*$`)

func BaseDir(dataDir string) string {
	return filepath.Join(dataDir, "wiki")
}

func List(dataDir string) ([]string, error) {
	dir := BaseDir(dataDir)
	ents, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		names = append(names, strings.TrimSuffix(e.Name(), ".md"))
	}
	return names, nil
}

func Read(dataDir, slug string) ([]byte, error) {
	if !slugRe.MatchString(slug) {
		return nil, os.ErrInvalid
	}
	return os.ReadFile(filepath.Join(BaseDir(dataDir), slug+".md"))
}

func Write(dataDir, slug string, body []byte) error {
	if !slugRe.MatchString(slug) {
		return os.ErrInvalid
	}
	dir := BaseDir(dataDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(dir, slug+".md.tmp")
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, slug+".md"))
}
