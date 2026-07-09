# LilAgent

LilAgent is a small learning project for building a CLI coding agent in Go.

The first version keeps the architecture intentionally simple:

- a `chat` CLI command
- an agent loop that can decide between `tool_call` and `final`
- a minimal OpenAI-compatible client
- a small tool registry for repository inspection

## Current Capabilities

The agent can use these tools inside the current workspace:

- `list_files`
- `read_file`
- `search_text`
- `run_command`

The model is asked to return JSON only:

```json
{"type":"tool_call","tool":"read_file","reason":"inspect the entrypoint","input":{"path":"main.go"}}
```

or:

```json
{"type":"final","reason":"enough evidence gathered","message":"Here is how the project starts..."}
```

## Run It

Set environment variables:

```powershell
$env:OPENAI_API_KEY="your-key"
$env:OPENAI_MODEL="gpt-4.1-mini"
```

Then run:

```powershell
go run . chat "Explain how this repository is structured"
```

Or start interactive mode:

```powershell
go run . chat
```

Helpful flags:

```powershell
go run . chat -trace -max-steps 8 "Find the entrypoint and explain how to run this project"
```

## Project Layout

```text
cmd/
  root.go         command routing
  chat.go         chat command and REPL
internal/agent/
  loop.go         core agent loop
  prompt.go       system prompt builder
internal/llm/
  client.go       OpenAI-compatible chat client
internal/tools/
  tool.go         tool interface and registry
  *.go            concrete tools
```

## Good Next Steps

1. Add `write_file` or `apply_patch` so the agent can edit code.
2. Add conversation memory so multi-turn chat keeps context.
3. Add command allowlists or confirmations for safer execution.
4. Store execution traces so you can debug why the agent made a choice.
5. Add tests around tool input parsing and workspace path safety.

## Suggested Learning Roadmap

1. Make the current read-only agent reliable.
2. Add code editing.
3. Add automatic test execution after edits.
4. Add a planning mode for larger tasks.
5. Add model/provider abstraction if you want to compare backends.
