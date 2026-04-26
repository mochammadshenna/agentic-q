package agent

import (
	"context"
	"fmt"

	"agentic-q/internal/model"

	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
)

// NewArchitectAgent creates an architect agent using a reasoning-tier model.
func NewArchitectAgent(ctx context.Context, g *genkit.Genkit, router *model.Router) (agent.Agent, error) {
	// Leveling: Architecture suggestions require high reasoning capabilities.
	aiModel, err := router.Get(ctx, g, model.TierReasoning)
	if err != nil {
		return nil, fmt.Errorf("failed to get reasoning model: %w", err)
	}

	// Wrap Genkit model into ADK bridge for reasoning loop
	adkModel := model.NewADKBridge(g, aiModel)

	return llmagent.New(llmagent.Config{
		Name:        "architect",
		Instruction: "You are an expert software architect. Suggest backend Clean Architecture with Go code examples.",
		Model:       adkModel,
	})
}
