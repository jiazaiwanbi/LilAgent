package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jiazaiwanbi/LilAgent/internal/llm"
	"github.com/jiazaiwanbi/LilAgent/internal/tools"
)

type Config struct {
	Client    llm.Client
	Tools     *tools.Registry
	MaxSteps  int
	Workspace string
	Trace     bool
}

type Agent struct {
	client    llm.Client
	tools     *tools.Registry
	maxSteps  int
	workspace string
	trace     bool
}

type Result struct {
	Final string
	Steps []StepTrace
}

type StepTrace struct {
	Step        int
	Kind        string
	Tool        string
	Reason      string
	Input       string
	Observation string
}

type modelAction struct {
	Type    string          `json:"type"`
	Message string          `json:"message"`
	Reason  string          `json:"reason"`
	Tool    string          `json:"tool"`
	Input   json.RawMessage `json:"input"`
}

func New(cfg Config) *Agent {
	maxSteps := cfg.MaxSteps
	if maxSteps <= 0 {
		maxSteps = 6
	}

	return &Agent{
		client:    cfg.Client,
		tools:     cfg.Tools,
		maxSteps:  maxSteps,
		workspace: cfg.Workspace,
		trace:     cfg.Trace,
	}
}

func (a *Agent) Run(ctx context.Context, task string) (*Result, error) {
	messages := []llm.Message{
		{Role: "user", Content: task},
	}

	result := &Result{}
	systemPrompt := BuildSystemPrompt(a.workspace, a.tools.Describe())

	for step := 1; step <= a.maxSteps; step++ {
		reply, err := a.client.Complete(ctx, llm.Request{
			SystemPrompt: systemPrompt,
			Messages:     messages,
		})
		if err != nil {
			return nil, err
		}

		action, ok := parseModelAction(reply.Content)
		if !ok {
			result.Final = strings.TrimSpace(reply.Content)
			result.Steps = append(result.Steps, StepTrace{
				Step:   step,
				Kind:   "final",
				Reason: "model returned plain text",
			})
			return result, nil
		}

		switch action.Type {
		case "final":
			result.Final = strings.TrimSpace(action.Message)
			result.Steps = append(result.Steps, StepTrace{
				Step:   step,
				Kind:   "final",
				Reason: action.Reason,
			})
			return result, nil
		case "tool_call":
			observation, err := a.tools.Execute(ctx, action.Tool, action.Input)
			if err != nil {
				observation = fmt.Sprintf("tool error: %v", err)
			}

			trace := StepTrace{
				Step:        step,
				Kind:        "tool_call",
				Tool:        action.Tool,
				Reason:      action.Reason,
				Input:       compactJSON(action.Input),
				Observation: observation,
			}
			result.Steps = append(result.Steps, trace)

			if a.trace {
				fmt.Printf("[step %d] tool=%s\n", step, action.Tool)
				if trace.Reason != "" {
					fmt.Printf("reason: %s\n", trace.Reason)
				}
				if trace.Input != "" {
					fmt.Printf("input: %s\n", trace.Input)
				}
				fmt.Printf("observation:\n%s\n\n", observation)
			}

			messages = append(messages,
				llm.Message{Role: "assistant", Content: reply.Content},
				llm.Message{
					Role: "user",
					Content: fmt.Sprintf(
						"TOOL RESULT for %s:\n%s\n\nDecide the next best step. Return JSON only.",
						action.Tool,
						observation,
					),
				},
			)
		default:
			result.Final = strings.TrimSpace(reply.Content)
			return result, nil
		}
	}

	return &Result{
		Final: "I hit the maximum number of steps before reaching a final answer. Try raising -max-steps or narrowing the task.",
		Steps: result.Steps,
	}, nil
}

func parseModelAction(raw string) (modelAction, bool) {
	var action modelAction
	if err := json.Unmarshal([]byte(raw), &action); err != nil {
		return modelAction{}, false
	}

	action.Type = strings.TrimSpace(action.Type)
	if action.Type == "" {
		return modelAction{}, false
	}

	return action, true
}

func compactJSON(value json.RawMessage) string {
	if len(value) == 0 {
		return ""
	}

	var decoded any
	if err := json.Unmarshal(value, &decoded); err != nil {
		return string(value)
	}

	out, err := json.Marshal(decoded)
	if err != nil {
		return string(value)
	}

	return string(out)
}
