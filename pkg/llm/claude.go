package llm

type Claude struct {
	Name string
}

// var ClaudeClient *Claude

// func init() {
// 	ClaudeClient = &Claude{
// 		Name: "Claude",
// 	}
// 	// llmClientMap["Claude"] = ClaudeClient
// }

func (c *Claude) Call(input []Message) (output Message, err error) {

	return Message{
		Role: "assistant",
		Contents: []Content{
			{
				Type: "text",
				Text: "",
			},
		},
	}, nil
}
