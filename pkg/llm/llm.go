package llm

import (
	"fmt"
)

type LLM interface {
	Call(input []Message) (output Message, err error)
}

type Message struct {
	Role     string
	Contents []Content
}

type Content struct {
	Text string
	Type string
	Name string
}

const RoleUser string = "user"
const RoleTool string = "tool"
const RoleAssistant string = "assistant"

const ContentTypeTool string = "tool_use"
const ContentTypeText string = "text"
const ContentTypeToolResult string = "tool_result"

// var llmClientMap map[string]LLM

func New(provider string) (LLM, error) {
	switch provider {
	case "claude":
		return &Claude{}, nil
	case "openai":
		return &OpenAI{}, nil
	}
	return nil, fmt.Errorf("undefined provider %s", provider)
}

// func GetCurrentLLM() (client LLM, err error) {
// 	llmName := os.Getenv("provider")
// 	// client := llmClientMap[llmName]
// 	client, err = New(llmName)
// 	if err != nil {
// 		return
// 	}
// 	return
// }
