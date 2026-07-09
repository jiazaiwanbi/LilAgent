package agent

import (
	"fmt"
	"strings"

	"github.com/jiazaiwanbi/LilAgent/internal/tools"
)

func BuildSystemPrompt(workspace string, availableTools []tools.Descriptor) string {
	var b strings.Builder

	b.WriteString("You are LilAgent, a careful CLI coding agent.\n")
	b.WriteString("You help the user inspect a local codebase, explain findings, and run safe commands.\n")
	b.WriteString(fmt.Sprintf("Workspace root: %s\n", workspace))
	b.WriteString("Only use the tools listed below.\n")
	b.WriteString("You must respond with JSON only.\n")
	b.WriteString("Two valid response shapes are:\n")
	b.WriteString(`{"type":"tool_call","tool":"tool_name","reason":"why you need it","input":{}}` + "\n")
	b.WriteString(`{"type":"final","reason":"why you can answer now","message":"your answer to the user"}` + "\n")
	b.WriteString("Use tools before making claims about repository contents.\n")
	b.WriteString("Keep tool inputs minimal and precise.\n")
	b.WriteString("If a tool fails, adapt and continue when possible.\n")
	b.WriteString("\nAvailable tools:\n")

	for _, tool := range availableTools {
		b.WriteString(fmt.Sprintf("- %s: %s\n", tool.Name, tool.Description))
	}

	return b.String()
}
