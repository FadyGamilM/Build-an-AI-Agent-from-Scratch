package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/FadyGamilM/build-ai-agent-from-scratch/agent"
	"github.com/joho/godotenv"
	"google.golang.org/genai"
)

func main() {
	_ = godotenv.Load() // ponytail: .env optional, real env vars also work
	ctx := context.Background()

	// Start tracing to Laminar; the deferred shutdown flushes the last spans on exit.
	shutdown, err := agent.InitTracing(ctx)
	if err != nil {
		log.Println("tracing disabled:", err)
	} else {
		defer shutdown(ctx)
	}

	// Reads GEMINI_API_KEY / GOOGLE_API_KEY from the environment.
	client, err := genai.NewClient(ctx, &genai.ClientConfig{Backend: genai.BackendGeminiAPI})
	if err != nil {
		log.Fatal(err)
	}

	var history []*genai.Content
	in := bufio.NewScanner(os.Stdin)
	for fmt.Print("\n> "); in.Scan(); fmt.Print("\n> ") {
		history, err = agent.Run(ctx, client, in.Text(), history, agent.Callbacks{
			OnToken:    func(s string) { fmt.Print(s) },
			OnComplete: func(full string) { fmt.Printf("\n[done, %d chars]", len(full)) },
			OnToolCallStart: func(name string, args map[string]any) {
				fmt.Printf("\n[tool call: %s %v]\n", name, args)
			},
			OnToolCallEnd: func(name, result string) { fmt.Printf("[tool result: %s]\n", result) },
		})
		if err != nil {
			fmt.Println("\nerror:", err)
		}
	}
}
