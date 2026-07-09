package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type ReadFileTool struct {
	workspace string
}

type readFileInput struct {
	Path      string `json:"path"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
	MaxBytes  int    `json:"max_bytes"`
}

func NewReadFileTool(workspace string) *ReadFileTool {
	return &ReadFileTool{workspace: workspace}
}

func (t *ReadFileTool) Descriptor() Descriptor {
	return Descriptor{
		Name:        "read_file",
		Description: "Read a file from the workspace. Input: {\"path\":\"main.go\",\"start_line\":1,\"end_line\":120}",
	}
}

func (t *ReadFileTool) Run(_ context.Context, input json.RawMessage) (string, error) {
	var in readFileInput
	if err := json.Unmarshal(input, &in); err != nil {
		return "", fmt.Errorf("decode input: %w", err)
	}

	path, err := resolveWithinWorkspace(t.workspace, in.Path)
	if err != nil {
		return "", err
	}

	content, err := readTextFile(path)
	if err != nil {
		return "", err
	}

	if in.StartLine <= 0 && in.EndLine <= 0 {
		maxBytes := in.MaxBytes
		if maxBytes <= 0 {
			maxBytes = 12000
		}
		return trimOutput(content, maxBytes), nil
	}

	lines := strings.Split(content, "\n")
	start := in.StartLine
	if start <= 0 {
		start = 1
	}

	end := in.EndLine
	if end <= 0 || end > len(lines) {
		end = len(lines)
	}

	if start > len(lines) {
		return "", fmt.Errorf("start_line %d is beyond the end of the file", start)
	}

	if start > end {
		return "", fmt.Errorf("start_line must be <= end_line")
	}

	snippet := strings.Join(lines[start-1:end], "\n")
	return formatWithLineNumbers(snippet, start), nil
}
