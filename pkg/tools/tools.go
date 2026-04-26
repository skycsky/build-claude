package tools

import "fmt"

type Tools interface {
	Exec(params ...string) (string, error)
}

const ToolReadFile string = "read"
const ToolListFile string = "ls"
const ToolGrep string = "grep"

var ToolsMap = make(map[string]Tools, 10)

func init() {
	ToolsMap[ToolReadFile] = &ReadTool{}
}

func Exec(name string, params ...string) (output string, err error) {
	if tool, ok := ToolsMap[name]; ok {
		output, err = tool.Exec(params...)
		return
	}
	return "", fmt.Errorf("tool not found: %s", name)
}
