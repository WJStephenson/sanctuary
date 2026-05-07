package search

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type Match struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

func Ripgrep(ctx context.Context, root, query string) ([]Match, error) {
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("empty query")
	}
	rg, err := exec.LookPath("rg")
	if err != nil {
		return nil, fmt.Errorf("ripgrep (rg) not found on PATH")
	}
	cmd := exec.CommandContext(ctx, rg, "--json", "--max-count", "40", "--hidden", query, root)
	var outb, errb bytes.Buffer
	cmd.Stdout = &outb
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return nil, nil
		}
		if errb.Len() > 0 {
			return nil, fmt.Errorf("%w: %s", err, errb.String())
		}
		return nil, err
	}
	var matches []Match
	s := bufio.NewScanner(&outb)
	for s.Scan() {
		var wrap struct {
			Type string `json:"type"`
			Data struct {
				Path struct {
					Text string `json:"text"`
				} `json:"path"`
				LineNumber int    `json:"line_number"`
				Lines      struct {
					Text string `json:"text"`
				} `json:"lines"`
			} `json:"data"`
		}
		if json.Unmarshal(s.Bytes(), &wrap) != nil {
			continue
		}
		if wrap.Type != "match" {
			continue
		}
		matches = append(matches, Match{
			Path: wrap.Data.Path.Text,
			Line: wrap.Data.LineNumber,
			Text: strings.TrimSpace(wrap.Data.Lines.Text),
		})
	}
	return matches, s.Err()
}
