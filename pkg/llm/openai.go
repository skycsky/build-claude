package llm

type OpenAI struct {
	Name string
}

// var OpenAIClient *OpenAI

// func init() {
// 	OpenAIClient = &OpenAI{
// 		Name: "OpenAI",
// 	}
// 	// llmClientMap["OpenAI"] = OpenAIClient
// }

func (o *OpenAI) Call(input []Message) (output Message, err error) {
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
