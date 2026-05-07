package gitops

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func ResolveCommit(r *git.Repository, ref string) (*object.Commit, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		ref = "HEAD"
	}
	if len(ref) == 40 {
		h := plumbing.NewHash(ref)
		c, err := r.CommitObject(h)
		if err == nil {
			return c, nil
		}
	}
	rev, err := r.ResolveRevision(plumbing.Revision(ref))
	if err != nil {
		rev, err = r.ResolveRevision(plumbing.Revision("refs/heads/" + ref))
		if err != nil {
			return nil, err
		}
	}
	return r.CommitObject(*rev)
}

type TreeEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Type string `json:"type"`
	Mode string `json:"mode"`
}

func ListTree(repoPath, ref, subPath string) ([]TreeEntry, error) {
	abs, err := filepath.Abs(repoPath)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(abs); err != nil {
		return nil, err
	}
	r, err := git.PlainOpen(abs)
	if err != nil {
		return nil, err
	}
	c, err := ResolveCommit(r, ref)
	if err != nil {
		return nil, err
	}
	t, err := c.Tree()
	if err != nil {
		return nil, err
	}
	subPath = strings.Trim(subPath, "/")
	var cur *object.Tree = t
	if subPath != "" {
		for _, part := range strings.Split(subPath, "/") {
			if part == "" || part == "." {
				continue
			}
			next, err := cur.Tree(part)
			if err != nil {
				return nil, err
			}
			cur = next
		}
	}
	var out []TreeEntry
	for _, e := range cur.Entries {
		tp := "blob"
		if e.Mode == filemode.Dir {
			tp = "tree"
		}
		p := subPath
		if p != "" {
			p += "/"
		}
		p += e.Name
		out = append(out, TreeEntry{
			Name: e.Name,
			Path: p,
			Type: tp,
			Mode: e.Mode.String(),
		})
	}
	return out, nil
}

func BlobContent(repoPath, ref, filePath string, maxBytes int) ([]byte, string, error) {
	if maxBytes <= 0 {
		maxBytes = 4 << 20
	}
	abs, err := filepath.Abs(repoPath)
	if err != nil {
		return nil, "", err
	}
	r, err := git.PlainOpen(abs)
	if err != nil {
		return nil, "", err
	}
	c, err := ResolveCommit(r, ref)
	if err != nil {
		return nil, "", err
	}
	t, err := c.Tree()
	if err != nil {
		return nil, "", err
	}
	f, err := t.File(filePath)
	if err != nil {
		return nil, "", err
	}
	reader, err := f.Blob.Reader()
	if err != nil {
		return nil, "", err
	}
	defer reader.Close()
	lr := io.LimitReader(reader, int64(maxBytes)+1)
	b, err := io.ReadAll(lr)
	if err != nil {
		return nil, "", err
	}
	if len(b) > maxBytes {
		return nil, "", fmt.Errorf("blob exceeds limit")
	}
	mode := "application/octet-stream"
	if strings.HasSuffix(strings.ToLower(filePath), ".md") {
		mode = "text/markdown; charset=utf-8"
	} else if strings.HasSuffix(strings.ToLower(filePath), ".go") ||
		strings.HasSuffix(strings.ToLower(filePath), ".ts") ||
		strings.HasSuffix(strings.ToLower(filePath), ".svelte") {
		mode = "text/plain; charset=utf-8"
	}
	return b, mode, nil
}

func HeadHash(repoPath string) (string, error) {
	abs, err := filepath.Abs(repoPath)
	if err != nil {
		return "", err
	}
	r, err := git.PlainOpen(abs)
	if err != nil {
		return "", err
	}
	h, err := r.Head()
	if err != nil {
		return "", err
	}
	return h.Hash().String(), nil
}
