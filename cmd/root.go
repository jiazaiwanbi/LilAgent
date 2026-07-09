package cmd

import (
	"fmt"
	"io"
	"os"
)

func Execute() error {
	if len(os.Args) < 2 {
		printUsage(os.Stdout)
		return nil
	}

	switch os.Args[1] {
	case "chat":
		return runChat(os.Args[2:])
	case "help", "--help", "-h":
		printUsage(os.Stdout)
		return nil
	default:
		printUsage(os.Stderr)
		return fmt.Errorf("unknown command %q", os.Args[1])
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "LilAgent")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  lilagent chat [task]")
	fmt.Fprintln(w, "  lilagent chat -task \"explain how this repo starts\"")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Environment:")
	fmt.Fprintln(w, "  OPENAI_API_KEY   API key for an OpenAI-compatible endpoint")
	fmt.Fprintln(w, "  OPENAI_MODEL     Model name, default: gpt-4.1-mini")
	fmt.Fprintln(w, "  OPENAI_BASE_URL  Base URL, default: https://api.openai.com/v1")
}
