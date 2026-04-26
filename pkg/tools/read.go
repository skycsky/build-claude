package tools

import "os"

type ReadTool struct {
}

var CmdRead *ReadTool

func (r *ReadTool) Exec(path ...string) (content string, err error) {
	result, err := os.ReadFile(path[0])
	if err != nil {
		return
	}
	content = string(result)
	return
}
