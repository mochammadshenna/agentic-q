package agent

import (
	"context"
	"fmt"

	"agentic-q/internal/model"
	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	adktool "google.golang.org/adk/tool"
	"google.golang.org/adk/tool/geminitool"
)

// NewChatAgent creates a stateful chat agent using a smart-tier model.
func NewChatAgent(ctx context.Context, g *genkit.Genkit, router *model.Router) (agent.Agent, error) {
	// Leveling: Chat requires balanced capability and speed.
	aiModel, err := router.Get(ctx, g, model.TierSmart)
	if err != nil {
		return nil, fmt.Errorf("failed to get smart model: %w", err)
	}

	// Wrap Genkit model into ADK bridge
	adkModel := model.NewADKBridge(g, aiModel)

	return llmagent.New(llmagent.Config{
		Name:        "chat",
		Instruction: "You are a smart AI assistant for Archipelago Hotels network management. You have access to Google Search.",
		Model:       adkModel,
		Tools:       []adktool.Tool{geminitool.GoogleSearch{}},
	})
}
