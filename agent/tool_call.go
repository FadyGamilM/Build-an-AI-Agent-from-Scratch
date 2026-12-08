package agent

import (
	"time"

	"google.golang.org/genai"
)

type Tool struct {
	Declaration *genai.FunctionDeclaration
	Execute     func(args map[string]any) string
}

var Tools = map[string]Tool{
	"get_current_date_time": {
		Declaration: &genai.FunctionDeclaration{
			Name:        "get_current_date_time",
			Description: "use this tool when you need to know the current date and time, use it whenever you need to know the time or date or both for any task needed this.",
		},
		Execute: func(args map[string]any) string {
			return time.Now().Format(time.RFC1123)
		},
	},
}

func RunTool(toolName string, args map[string]any) string {
	tool, ok := Tools[toolName]
	if !ok {
		// the LLm model can hallucinate, but we shouldn't fatal or panic here because
		// we will end the agent loop, instead we return a normal plain english string
		// and the LLM will udnerstand and recover (should be !)
		return "Unknown tool: " + toolName
	}

	return tool.Execute(args)
}

// toolDeclarations is the list of tools Gemini is told about (the "menu").
func toolDeclarations() []*genai.Tool {
	var decls []*genai.FunctionDeclaration
	for _, t := range Tools {
		decls = append(decls, t.Declaration)
	}
	return []*genai.Tool{{FunctionDeclarations: decls}}
}
