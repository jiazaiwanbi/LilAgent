package tools

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func resolveWithinWorkspace(workspace, requested string) (string, error) {
	if strings.TrimSpace(requested) == "" {
		return "", fmt.Errorf("path is required")
	}

	cleaned := requested
	if !filepath.IsAbs(cleaned) {
		cleaned = filepath.Join(workspace, cleaned)
	}

	abs, err := filepath.Abs(cleaned)
	if err != nil {
		return "", err
	}

	relative, err := filepath.Rel(workspace, abs)
	if err != nil {
		return "", err
	}

	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes workspace", requested)
	}

	return abs, nil
}

func trimOutput(text string, limit int) string {
	if limit <= 0 || len(text) <= limit {
		return text
	}

	return text[:limit] + "\n...[truncated]..."
}

func formatWithLineNumbers(text string, startLine int) string {
	if startLine <= 0 {
		startLine = 1
	}

	var b strings.Builder
	scanner := bufio.NewScanner(strings.NewReader(text))
	lineNumber := startLine

	for scanner.Scan() {
		fmt.Fprintf(&b, "%4d | %s\n", lineNumber, scanner.Text())
		lineNumber++
	}

	return b.String()
}

func readTextFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func matchPath(path, pattern string) bool {
	if pattern == "" || pattern == "*" || pattern == "**/*" {
		return true
	}

	slashedPath := filepath.ToSlash(path)
	slashedPattern := filepath.ToSlash(pattern)

	matched, err := filepath.Match(slashedPattern, slashedPath)
	if err == nil && matched {
		return true
	}

	matched, err = filepath.Match(slashedPattern, filepath.Base(slashedPath))
	return err == nil && matched
}
