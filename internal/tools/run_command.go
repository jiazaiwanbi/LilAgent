package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type RunCommandTool struct {
	workspace string
}

type runCommandInput struct {
	Command    string `json:"command"`
	TimeoutSec int    `json:"timeout_sec"`
}

func NewRunCommandTool(workspace string) *RunCommandTool {
	return &RunCommandTool{workspace: workspace}
}

func (t *RunCommandTool) Descriptor() Descriptor {
	return Descriptor{
		Name:        "run_command",
		Description: "Run a shell command inside the workspace. Input: {\"command\":\"go test ./...\",\"timeout_sec\":20}",
	}
}

func (t *RunCommandTool) Run(ctx context.Context, input json.RawMessage) (string, error) {
	var in runCommandInput
	if err := json.Unmarshal(input, &in); err != nil {
		return "", fmt.Errorf("decode input: %w", err)
	}

	command := strings.TrimSpace(in.Command)
	if command == "" {
		return "", fmt.Errorf("command is required")
	}

	timeoutSec := in.TimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = 15
	}
	if timeoutSec > 60 {
		timeoutSec = 60
	}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-lc", command)
	}
	cmd.Dir = t.workspace

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := strings.TrimSpace(stdout.String())
	errOutput := strings.TrimSpace(stderr.String())

	var b strings.Builder
	if output != "" {
		b.WriteString("stdout:\n")
		b.WriteString(output)
		b.WriteString("\n")
	}
	if errOutput != "" {
		b.WriteString("stderr:\n")
		b.WriteString(errOutput)
		b.WriteString("\n")
	}

	if ctx.Err() == context.DeadlineExceeded {
		b.WriteString(fmt.Sprintf("command timed out after %d seconds\n", timeoutSec))
		return trimOutput(strings.TrimSpace(b.String()), 12000), nil
	}

	if err != nil {
		b.WriteString(fmt.Sprintf("exit error: %v\n", err))
		return trimOutput(strings.TrimSpace(b.String()), 12000), nil
	}

	if b.Len() == 0 {
		b.WriteString("command completed with no output")
	}

	return trimOutput(strings.TrimSpace(b.String()), 12000), nil
}
