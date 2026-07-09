package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
)

type SearchTextTool struct {
	workspace string
}

type searchTextInput struct {
	Query string `json:"query"`
	Glob  string `json:"glob"`
	Limit int    `json:"limit"`
}

func NewSearchTextTool(workspace string) *SearchTextTool {
	return &SearchTextTool{workspace: workspace}
}

func (t *SearchTextTool) Descriptor() Descriptor {
	return Descriptor{
		Name:        "search_text",
		Description: "Search for text in the workspace. Input: {\"query\":\"main\",\"glob\":\"*.go\",\"limit\":20}",
	}
}

func (t *SearchTextTool) Run(ctx context.Context, input json.RawMessage) (string, error) {
	var in searchTextInput
	if err := json.Unmarshal(input, &in); err != nil {
		return "", fmt.Errorf("decode input: %w", err)
	}

	if strings.TrimSpace(in.Query) == "" {
		return "", fmt.Errorf("query is required")
	}

	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}

	if out, err := t.runRipgrep(ctx, in, limit); err == nil {
		return out, nil
	}

	return t.runFallback(in, limit)
}

func (t *SearchTextTool) runRipgrep(ctx context.Context, in searchTextInput, limit int) (string, error) {
	args := []string{
		"--line-number",
		"--color", "never",
		"-m", fmt.Sprintf("%d", limit),
		in.Query,
		".",
	}
	if strings.TrimSpace(in.Glob) != "" {
		args = append([]string{"-g", in.Glob}, args...)
	}

	cmd := exec.CommandContext(ctx, "rg", args...)
	cmd.Dir = t.workspace

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		return "No matches found.", nil
	}

	return trimOutput(output, 12000), nil
}

func (t *SearchTextTool) runFallback(in searchTextInput, limit int) (string, error) {
	query := strings.ToLower(in.Query)
	matches := make([]string, 0, limit)

	err := filepath.WalkDir(t.workspace, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		rel, err := filepath.Rel(t.workspace, path)
		if err != nil {
			return err
		}

		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}

		if !matchPath(rel, in.Glob) {
			return nil
		}

		content, err := readTextFile(path)
		if err != nil {
			return nil
		}

		lines := strings.Split(content, "\n")
		for idx, line := range lines {
			if strings.Contains(strings.ToLower(line), query) {
				matches = append(matches, fmt.Sprintf("%s:%d:%s", filepath.ToSlash(rel), idx+1, strings.TrimSpace(line)))
				if len(matches) >= limit {
					return fs.SkipAll
				}
			}
		}

		return nil
	})
	if err != nil && err != fs.SkipAll {
		return "", err
	}

	if len(matches) == 0 {
		return "No matches found.", nil
	}

	return strings.Join(matches, "\n"), nil
}
