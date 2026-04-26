package flow

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"agentic-q/cmd/config"
	"agentic-q/internal/agent"
	"agentic-q/internal/model"
	"github.com/firebase/genkit/go/core/api"
	"github.com/firebase/genkit/go/genkit"
	adkagent "google.golang.org/adk/agent"
	"google.golang.org/adk/runner"
	"google.golang.org/adk/session"
	"google.golang.org/genai"
)

type Flows struct {
	Architect api.Action
	Chat      api.Action
}

type ArchitectRequest struct {
	ProjectContext string `json:"projectContext"`
}

type ChatRequest struct {
	Message string `json:"message"`
}

type ChatResponse struct {
	Reply string `json:"reply"`
}

type ArchitectTask struct {
	Perspective string
	Input       string
}

type ArchitectResult struct {
	Perspective string
	Output      string
	Error       error
}

func generateSessionID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

// RegisterFlows initializes all Genkit flows with multi-vendor support.
func RegisterFlows(ctx context.Context, g *genkit.Genkit, sessionService session.Service, cfg *config.AppConfig) (*Flows, error) {
	// Initialize Model Router
	router := model.NewRouter(cfg)

	// Initialize ADK Agents with dynamic model selection
	archAgent, err := agent.NewArchitectAgent(ctx, g, router)
	if err != nil {
		return nil, err
	}

	chatAgent, err := agent.NewChatAgent(ctx, g, router)
	if err != nil {
		return nil, err
	}

	// Flow 1: Architect (Concurrent Worker Pool Pattern)
	architectFlow := genkit.DefineFlow(g, "architectFlow", func(ctx context.Context, input *ArchitectRequest) (string, error) {
		if input == nil || input.ProjectContext == "" {
			return "", fmt.Errorf("projectContext cannot be empty")
		}

		perspectives := []string{
			"Folder Structure and Clean Architecture layers",
			"Data Flow and Dependency Injection strategy",
			"Key Interfaces and Core Domain Models",
		}

		numWorkers := 3
		tasksCh := make(chan ArchitectTask, len(perspectives))
		resultsCh := make(chan ArchitectResult, len(perspectives))
		var wg sync.WaitGroup

		for i := 0; i < numWorkers; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				for task := range tasksCh {
					select {
					case <-ctx.Done():
						resultsCh <- ArchitectResult{Perspective: task.Perspective, Error: ctx.Err()}
						return
					default:
					}

					workerSessID := fmt.Sprintf("arch-%d-%d", time.Now().UnixNano(), workerID)
					_, _ = sessionService.Create(ctx, &session.CreateRequest{
						AppName:   cfg.ActiveProvider,
						UserID:    "anonymous",
						SessionID: workerSessID,
					})

					r, err := runner.New(runner.Config{
						AppName:        cfg.ActiveProvider,
						Agent:          archAgent,
						SessionService: sessionService,
					})
					if err != nil {
						resultsCh <- ArchitectResult{Perspective: task.Perspective, Error: err}
						continue
					}

					prompt := fmt.Sprintf("Analyze from perspective: %s. Project context: %s", task.Perspective, task.Input)
					msg := &genai.Content{Parts: []*genai.Part{{Text: prompt}}}

					var runErr error
					var sb strings.Builder
					for event, err := range r.Run(ctx, "anonymous", workerSessID, msg, adkagent.RunConfig{}) {
						if err != nil {
							runErr = err
							break
						}
						if event.Content != nil {
							for _, part := range event.Content.Parts {
								sb.WriteString(part.Text)
							}
						}
					}
					resultsCh <- ArchitectResult{Perspective: task.Perspective, Output: sb.String(), Error: runErr}
				}
			}(i)
		}

		for _, p := range perspectives {
			tasksCh <- ArchitectTask{Perspective: p, Input: input.ProjectContext}
		}
		close(tasksCh)

		go func() {
			wg.Wait()
			close(resultsCh)
		}()

		var finalOutput strings.Builder
		for res := range resultsCh {
			if res.Error != nil {
				return "", fmt.Errorf("error in perspective %q: %w", res.Perspective, res.Error)
			}
			finalOutput.WriteString(fmt.Sprintf("### Perspective: %s\n%s\n\n", res.Perspective, res.Output))
		}

		return finalOutput.String(), nil
	})

	// Flow 2: Chat (Stateful conversation)
	chatFlow := genkit.DefineFlow(g, "chatFlow", func(ctx context.Context, input *ChatRequest) (*ChatResponse, error) {
		sessID := "ui-default-chat-session"

		_, _ = sessionService.Create(ctx, &session.CreateRequest{
			AppName:   cfg.ActiveProvider,
			UserID:    "anonymous",
			SessionID: sessID,
		})

		r, err := runner.New(runner.Config{
			AppName:        cfg.ActiveProvider,
			Agent:          chatAgent,
			SessionService: sessionService,
		})
		if err != nil {
			return nil, err
		}

		var sb strings.Builder
		msg := &genai.Content{Parts: []*genai.Part{{Text: input.Message}}}
		for event, err := range r.Run(ctx, "anonymous", sessID, msg, adkagent.RunConfig{}) {
			if err != nil {
				return nil, err
			}
			if event.Content != nil {
				for _, part := range event.Content.Parts {
					sb.WriteString(part.Text)
				}
			}
		}

		return &ChatResponse{
			Reply: sb.String(),
		}, nil
	})

	return &Flows{
		Architect: architectFlow,
		Chat:      chatFlow,
	}, nil
}
