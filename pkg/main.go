package main

import (
	"bufio"
	agentloop "build-claude/pkg/agent_loop"
	"build-claude/pkg/llm"
	"fmt"
	"os"
)

func main() {
	llmClient, err := llm.New("openai")
	if err != nil {
		panic("can't init llm")
	}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("> ")
	for scanner.Scan() {
		input := scanner.Text()
		if input == "" {
			fmt.Print("> ")
			continue
		}
		message := []llm.Message{{
			Role:     llm.RoleUser,
			Contents: []llm.Content{{Type: "text", Text: input}},
		}}
		err := agentloop.Loop(llmClient, message)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		fmt.Print("> ")
	}
}
