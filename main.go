package main

import (
	"context"
	"log"

	"jules/internal/ai"
	"jules/internal/executor"
	"jules/internal/github"
)

func main() {
	ctx := context.Background()

	// Initialize GitHub client.
	githubClient := github.NewClient(ctx, "YOUR_GITHUB_TOKEN")

	// Initialize AI component.
	// TODO: Define the AI flow.
	ai.DefineFlow("code-generation", nil)

	// Initialize executor.
	executor := executor.NewRunner()

	// TODO: Start Firestore listener.
	log.Println("Jules agent started.")
	select {}
}
