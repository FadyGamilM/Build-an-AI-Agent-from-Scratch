package agent

import (
	"context"
	"strings"

	"google.golang.org/genai"
)

const ModelName = "gemini-3.5-flash-lite"

// Callbacks is the seam between the agent core and any UI
type Callbacks struct {
	OnToken         func(string)
	OnComplete      func(string)
	OnToolCallStart func(name string, args map[string]any)
	OnToolCallEnd   func(name string, result string)
}

// streamTurn makes ONE call to the LLM and streams it.
// It returns the model's message exactly as received (to store in history),
// the plain text, and any tool calls the LLM asked for.
func streamTurn(ctx context.Context, client *genai.Client, history []*genai.Content, cb Callbacks) (*genai.Content, string, []*genai.FunctionCall, error) {
	cfg := &genai.GenerateContentConfig{
		// The system prompt is not part of history. LLM takes it separately in the config.
		SystemInstruction: genai.NewContentFromText(SystemPrompt, genai.RoleUser),
		// The tool "menu": what the LLM is allowed to ask us to run.
		Tools:      toolDeclarations(),
		ToolConfig: &genai.ToolConfig{},
	}

	var parts []*genai.Part
	var calls []*genai.FunctionCall
	var text strings.Builder

	for chunk, err := range client.Models.GenerateContentStream(ctx, ModelName, history, cfg) {
		if err != nil {
			return nil, "", nil, err
		}
		if len(chunk.Candidates) == 0 || chunk.Candidates[0].Content == nil {
			continue
		}
		// A chunk is a list of parts: some are text, some are function calls.
		for _, p := range chunk.Candidates[0].Content.Parts {
			// The stream can end with an empty part; the API rejects it if we send it back.
			if p.Text == "" && p.FunctionCall == nil && len(p.ThoughtSignature) == 0 {
				continue
			}
			parts = append(parts, p) // keep every part untouched (thought signatures live here)
			switch {
			case p.FunctionCall != nil:
				calls = append(calls, p.FunctionCall)
				if cb.OnToolCallStart != nil {
					cb.OnToolCallStart(p.FunctionCall.Name, p.FunctionCall.Args)
				}
			case p.Text != "" && !p.Thought:
				text.WriteString(p.Text)
				if cb.OnToken != nil {
					cb.OnToken(p.Text)
				}
			}
		}
	}
	return &genai.Content{Role: genai.RoleModel, Parts: parts}, text.String(), calls, nil
}

// Run handles one user message and returns the updated history.
// Lesson 6: at most ONE tool round (ask -> run -> send back). The real loop comes in lesson 14+.
func Run(ctx context.Context, client *genai.Client, userMessage string, history []*genai.Content, cb Callbacks) ([]*genai.Content, error) {
	// Save the user's message. LLM is stateless, so history is its only memory.
	history = append(history, genai.NewContentFromText(userMessage, genai.RoleUser))

	// Call 1: the LLM either answers in text, or asks for tool(s).
	content, reply, calls, err := streamTurn(ctx, client, history, cb)
	if err != nil {
		return history, err
	}
	// Save the model's message as received, or the LLM forgets what it said.
	history = append(history, content)

	if len(calls) > 0 {
		// We run the tools. The LLM never executes anything.
		var results []*genai.Part
		for _, c := range calls {
			out := RunTool(c.Name, c.Args)
			if cb.OnToolCallEnd != nil {
				cb.OnToolCallEnd(c.Name, out)
			}
			results = append(results, genai.NewPartFromFunctionResponse(c.Name, map[string]any{"result": out}))
		}
		// The results go back as a "user" message made of FunctionResponse parts.
		history = append(history, &genai.Content{Role: genai.RoleUser, Parts: results})

		// Call 2: the LLM now writes the final answer using the tool result.
		content, text, _, err := streamTurn(ctx, client, history, cb)
		if err != nil {
			return history, err
		}
		history = append(history, content)
		reply += text
	}

	if cb.OnComplete != nil {
		cb.OnComplete(reply)
	}
	return history, nil
}
