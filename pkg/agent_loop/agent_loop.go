package agentloop

import (
	"build-claude/pkg/llm"
	"build-claude/pkg/tools"
)

func Loop(client llm.LLM, input []llm.Message) (err error) {
	// 1. call llm
	var result llm.Message
	for {
		result, err = client.Call(input)
		input = append(input, result)
		if err != nil {
			return
		}
		switch result.Role {
		case llm.RoleAssistant:
			return
		case llm.RoleTool:
			for _, content := range result.Contents {
				output, err := tools.Exec(content.Name, content.Text)
				if err != nil {
					return err
				}

				input = append(input, llm.Message{
					Role: llm.RoleTool,
					Contents: []llm.Content{{
						Type: content.Type,
						Name: content.Name,
						Text: output,
					}},
				})
			}
			continue
		}
	}
}
