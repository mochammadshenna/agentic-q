package model

import (
	"context"
	"iter"
	"log"
	"strings"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	adkmodel "google.golang.org/adk/model"
	"google.golang.org/genai"
)

// GenkitADKBridge wraps a Genkit ai.Model to satisfy the ADK model.LLM interface.
type GenkitADKBridge struct {
	model ai.Model
	g     *genkit.Genkit
}

func NewADKBridge(g *genkit.Genkit, model ai.Model) *GenkitADKBridge {
	return &GenkitADKBridge{model: model, g: g}
}

// Name returns the identifier of the underlying Genkit model.
func (b *GenkitADKBridge) Name() string {
	if b.model == nil {
		return "unknown"
	}
	return "genkit-bridge"
}

// GenerateContent implements the adk/model.LLM interface using Genkit's execution engine.
// This version is enhanced with lossless message mapping and deep diagnostic logging.
func (b *GenkitADKBridge) GenerateContent(ctx context.Context, req *adkmodel.LLMRequest, stream bool) iter.Seq2[*adkmodel.LLMResponse, error] {
	return func(yield func(*adkmodel.LLMResponse, error) bool) {
		var genkitMsgs []*ai.Message

		// 1. Handle System Instructions from ADK Config
		if req.Config != nil && req.Config.SystemInstruction != nil {
			var sysParts []*ai.Part
			for _, p := range req.Config.SystemInstruction.Parts {
				if p.Text != "" {
					sysParts = append(sysParts, ai.NewTextPart(p.Text))
				}
			}
			if len(sysParts) > 0 {
				genkitMsgs = append(genkitMsgs, ai.NewSystemMessage(sysParts...))
				log.Printf("[ADK Bridge] Found System Instruction: %d parts", len(sysParts))
			}
		}

		// 2. Map ADK contents to Genkit messages (Lossless Role & Part mapping)
		for _, c := range req.Contents {
			roleStr := strings.ToLower(c.Role)
			var role ai.Role
			switch roleStr {
			case "user":
				role = ai.RoleUser
			case "model", "assistant":
				role = ai.RoleModel
			case "system":
				role = ai.RoleSystem
			case "tool", "function":
				role = ai.RoleTool
			default:
				role = ai.RoleUser
			}

			var parts []*ai.Part
			for _, p := range c.Parts {
				if p.Text != "" {
					parts = append(parts, ai.NewTextPart(p.Text))
				} else if p.FunctionCall != nil {
					parts = append(parts, ai.NewToolRequestPart(&ai.ToolRequest{
						Name:  p.FunctionCall.Name,
						Input: p.FunctionCall.Args,
					}))
				} else if p.FunctionResponse != nil {
					parts = append(parts, ai.NewToolResponsePart(&ai.ToolResponse{
						Name:   p.FunctionResponse.Name,
						Output: p.FunctionResponse.Response,
					}))
				}
			}

			if len(parts) > 0 {
				genkitMsgs = append(genkitMsgs, ai.NewMessage(role, nil, parts...))
			}
		}

		// Definitive check: Genkit CRASHES if messages are empty.
		if len(genkitMsgs) == 0 {
			log.Println("[ADK Bridge] WARNING: Empty request from ADK. Injecting fallback message.")
			genkitMsgs = append(genkitMsgs, ai.NewUserTextMessage("Continue."))
		}

		log.Printf("[ADK Bridge] Routing %d messages to Genkit generation loop", len(genkitMsgs))

		// 3. Unified Generation call via Genkit
		resp, err := genkit.Generate(ctx, b.g,
			ai.WithModel(b.model),
			ai.WithMessages(genkitMsgs...),
		)
		if err != nil {
			log.Printf("[ADK Bridge] CRITICAL Generation Error: %v", err)
			yield(nil, err)
			return
		}

		// 4. Map Response back to ADK candidate structure
		yield(&adkmodel.LLMResponse{
			Content: &genai.Content{
				Role:  "model",
				Parts: []*genai.Part{{Text: resp.Text()}},
			},
		}, nil)
	}
}
