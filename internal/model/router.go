package model

import (
	"context"
	"fmt"
	"log"
	"strings"

	"agentic-q/cmd/config"
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

// Tier definitions for the Leveling System
const (
	TierFast      = "fast"      // Low cost, high speed
	TierSmart     = "smart"     // Balanced capability
	TierReasoning = "reasoning" // Deep reasoning
)

// Router maps abstract tiers to concrete, vendor-specific models dynamically from configuration.
type Router struct {
	provider string
	cfg      *config.AppConfig
}

// NewRouter creates a new instance of the model router.
func NewRouter(cfg *config.AppConfig) *Router {
	// Ensure provider string is completely clean for matching
	p := strings.ToLower(strings.TrimSpace(cfg.ActiveProvider))
	return &Router{
		provider: p,
		cfg:      cfg,
	}
}

// Get resolves the best ai.Model for a given tier based on the active provider's configuration.
func (r *Router) Get(ctx context.Context, g *genkit.Genkit, tier string) (ai.Model, error) {
	var modelID string

	switch r.provider {
	case "google":
		switch tier {
		case TierFast:
			modelID = "googleai/" + r.cfg.GoogleFastModel
		case TierReasoning:
			modelID = "googleai/" + r.cfg.GoogleReasoningModel
		default:
			modelID = "googleai/" + r.cfg.GoogleSmartModel
		}
	case "openai":
		switch tier {
		case TierFast:
			modelID = "openai/" + r.cfg.OpenAIFastModel
		case TierReasoning:
			modelID = "openai/" + r.cfg.OpenAIReasoningModel
		default:
			modelID = "openai/" + r.cfg.OpenAISmartModel
		}
	case "anthropic":
		switch tier {
		case TierFast:
			modelID = "anthropic/" + r.cfg.AnthropicFastModel
		case TierReasoning:
			modelID = "anthropic/" + r.cfg.AnthropicReasoningModel
		default:
			modelID = "anthropic/" + r.cfg.AnthropicSmartModel
		}
	case "deepseek":
		switch tier {
		case TierFast:
			modelID = "deepseek/" + r.cfg.DeepSeekFastModel
		case TierReasoning:
			modelID = "deepseek/" + r.cfg.DeepSeekReasoningModel
		default:
			modelID = "deepseek/" + r.cfg.DeepSeekSmartModel
		}
	case "xai":
		switch tier {
		case TierFast:
			modelID = "xai/" + r.cfg.XAIFastModel
		case TierReasoning:
			modelID = "xai/" + r.cfg.XAIReasoningModel
		default:
			modelID = "xai/" + r.cfg.XAISmartModel
		}
	case "ollama":
		switch tier {
		case TierFast:
			modelID = "ollama/" + r.cfg.OllamaFastModel
		case TierReasoning:
			modelID = "ollama/" + r.cfg.OllamaReasoningModel
		default:
			modelID = "ollama/" + r.cfg.OllamaSmartModel
		}
	default:
		log.Printf("[Router] WARNING: Unknown provider %q, falling back to googleai/gemini-2.0-flash", r.provider)
		modelID = "googleai/gemini-2.0-flash"
	}

	log.Printf("[Router] Resolving Tier %q -> Requesting Model %q", tier, modelID)

	// Unified lookup from the Genkit registry using the genkit package helper.
	m := genkit.LookupModel(g, modelID)
	if m == nil {
		return nil, fmt.Errorf("CRITICAL ERROR: model not found: %q. Ensure the provider plugin (%q) is initialized in main.go, the API key is valid, and the model name is correct in your .env", modelID, r.provider)
	}
	return m, nil
}
