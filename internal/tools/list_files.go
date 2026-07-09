package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

type ListFilesTool struct {
	workspace string
}

type listFilesInput struct {
	Pattern string `json:"pattern"`
	Limit   int    `json:"limit"`
}

func NewListFilesTool(workspace string) *ListFilesTool {
	return &ListFilesTool{workspace: workspace}
}

func (t *ListFilesTool) Descriptor() Descriptor {
	return Descriptor{
		Name:        "list_files",
		Description: "List files in the workspace. Input: {\"pattern\":\"optional glob-like pattern such as *.go or cmd/*\",\"limit\":100}",
	}
}

func (t *ListFilesTool) Run(_ context.Context, input json.RawMessage) (string, error) {
	var in listFilesInput
	if len(input) > 0 {
		if err := json.Unmarshal(input, &in); err != nil {
			return "", fmt.Errorf("decode input: %w", err)
		}
	}

	limit := in.Limit
	if limit <= 0 {
		limit = 100
	}

	paths := make([]string, 0, limit)
	err := filepath.WalkDir(t.workspace, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		rel, err := filepath.Rel(t.workspace, path)
		if err != nil {
			return err
		}

		if rel == "." {
			return nil
		}

		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}

		if !matchPath(rel, in.Pattern) {
			return nil
		}

		paths = append(paths, filepath.ToSlash(rel))
		if len(paths) >= limit {
			return fs.SkipAll
		}

		return nil
	})
	if err != nil && err != fs.SkipAll {
		return "", err
	}

	sort.Strings(paths)

	if len(paths) == 0 {
		return "No files matched.", nil
	}

	return strings.Join(paths, "\n"), nil
}
