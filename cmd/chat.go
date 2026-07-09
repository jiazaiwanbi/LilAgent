package cmd

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jiazaiwanbi/LilAgent/internal/agent"
	"github.com/jiazaiwanbi/LilAgent/internal/llm"
	"github.com/jiazaiwanbi/LilAgent/internal/tools"
)

func runChat(args []string) error {
	fs := flag.NewFlagSet("chat", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)

	task := fs.String("task", "", "Task to send to the agent")
	model := fs.String("model", envOrDefault("OPENAI_MODEL", "gpt-4.1-mini"), "Model name")
	baseURL := fs.String("base-url", envOrDefault("OPENAI_BASE_URL", "https://api.openai.com/v1"), "OpenAI-compatible base URL")
	workspace := fs.String("workspace", mustGetwd(), "Workspace root the agent may inspect")
	maxSteps := fs.Int("max-steps", 6, "Maximum tool-use iterations")
	trace := fs.Bool("trace", false, "Print tool traces")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *task == "" && fs.NArg() > 0 {
		*task = strings.Join(fs.Args(), " ")
	}

	root, err := filepath.Abs(*workspace)
	if err != nil {
		return fmt.Errorf("resolve workspace: %w", err)
	}

	toolRegistry := tools.NewRegistry(
		tools.NewListFilesTool(root),
		tools.NewReadFileTool(root),
		tools.NewSearchTextTool(root),
		tools.NewRunCommandTool(root),
	)

	client := llm.NewOpenAIClient(llm.Config{
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		BaseURL: *baseURL,
		Model:   *model,
		Timeout: 60 * time.Second,
	})

	codingAgent := agent.New(agent.Config{
		Client:    client,
		Tools:     toolRegistry,
		MaxSteps:  *maxSteps,
		Workspace: root,
		Trace:     *trace,
	})

	if *task != "" {
		return runSingleTask(codingAgent, *task)
	}

	return runREPL(codingAgent)
}

func runSingleTask(codingAgent *agent.Agent, task string) error {
	ctx := context.Background()
	result, err := codingAgent.Run(ctx, task)
	if err != nil {
		return err
	}

	fmt.Println(result.Final)
	return nil
}

func runREPL(codingAgent *agent.Agent) error {
	fmt.Println("LilAgent chat mode. Type 'exit' or 'quit' to stop.")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			return scanner.Err()
		}

		task := strings.TrimSpace(scanner.Text())
		switch task {
		case "":
			continue
		case "exit", "quit":
			return nil
		}

		ctx := context.Background()
		result, err := codingAgent.Run(ctx, task)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}

		fmt.Println(result.Final)
	}
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}

	return fallback
}

func mustGetwd() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}

	return wd
}
