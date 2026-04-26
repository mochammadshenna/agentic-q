package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"agentic-q/cmd/config"
	"agentic-q/internal/flow"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/api"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/anthropic"
	"github.com/firebase/genkit/go/plugins/compat_oai"
	"github.com/firebase/genkit/go/plugins/compat_oai/openai"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	"github.com/firebase/genkit/go/plugins/ollama"
	"github.com/gin-gonic/gin"
	"google.golang.org/adk/session"
)

// isValidKey checks if a key is present and is not a default template placeholder.
func isValidKey(key string) bool {
	k := strings.TrimSpace(key)
	if k == "" {
		return false
	}
	lk := strings.ToLower(k)
	if strings.HasPrefix(lk, "your-") {
		return false
	}
	if strings.HasPrefix(lk, "sk-") && len(k) < 15 {
		return false
	}
	return true
}

// isServerReachable performs a fast ping to check if a local server is running.
// This prevents initialization bottlenecks and error spam for offline local providers.
func isServerReachable(url string) bool {
	client := &http.Client{Timeout: 200 * time.Millisecond}
	// We just need a response, even a 404 is fine as it means the server is UP.
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return true
}

func main() {
	// 1. Context and Configuration
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.LoadConfig()

	// 2. Prepare Multi-Vendor Plugins
	var plugins []api.Plugin

	// Google AI (Gemini)
	if isValidKey(cfg.GoogleAPIKey) {
		plugins = append(plugins, &googlegenai.GoogleAI{APIKey: cfg.GoogleAPIKey})
	}

	// OpenAI
	if isValidKey(cfg.OpenAIAPIKey) {
		plugins = append(plugins, &openai.OpenAI{APIKey: cfg.OpenAIAPIKey})
	}

	// Anthropic
	if isValidKey(cfg.AnthropicAPIKey) {
		plugins = append(plugins, &anthropic.Anthropic{APIKey: cfg.AnthropicAPIKey})
	}

	// DeepSeek (via OpenAI Compatible)
	var deepseekPlugin *compat_oai.OpenAICompatible
	if isValidKey(cfg.DeepSeekAPIKey) {
		deepseekPlugin = &compat_oai.OpenAICompatible{
			Provider: "deepseek",
			APIKey:   cfg.DeepSeekAPIKey,
			BaseURL:  "https://api.deepseek.com/v1",
		}
		plugins = append(plugins, deepseekPlugin)
	}

	// xAI (via OpenAI Compatible)
	var xaiPlugin *compat_oai.OpenAICompatible
	if isValidKey(cfg.XAIAPIKey) {
		xaiPlugin = &compat_oai.OpenAICompatible{
			Provider: "xai",
			APIKey:   cfg.XAIAPIKey,
			BaseURL:  "https://api.x.ai/v1",
		}
		plugins = append(plugins, xaiPlugin)
	}

	// Ollama (Local) - Smart Init
	var ollamaPlugin *ollama.Ollama
	if cfg.OllamaAddress != "" && !strings.Contains(cfg.OllamaAddress, "your-") {
		isActive := cfg.ActiveProvider == "ollama"
		// If it's NOT the active provider, we only add it if the server is reachable.
		// If it IS active, we add it regardless so the app fails predictably if it's missing.
		if isActive || isServerReachable(cfg.OllamaAddress) {
			ollamaPlugin = &ollama.Ollama{ServerAddress: cfg.OllamaAddress}
			plugins = append(plugins, ollamaPlugin)
		} else {
			log.Printf("[Smart Init] Skipping Ollama initialization: Server at %s is unreachable.", cfg.OllamaAddress)
		}
	}

	// Initialize Genkit - This call triggers .Init() on all plugins.
	g := genkit.Init(ctx, genkit.WithPlugins(plugins...))

	// Define dynamic models for initialized plugins
	if ollamaPlugin != nil {
		modelsToDefine := map[string]bool{
			cfg.OllamaFastModel:      true,
			cfg.OllamaSmartModel:     true,
			cfg.OllamaReasoningModel: true,
		}
		for modelName := range modelsToDefine {
			ollamaPlugin.DefineModel(g, ollama.ModelDefinition{Name: modelName, Type: "chat"}, nil)
		}
	}

	if deepseekPlugin != nil {
		models := map[string]bool{
			cfg.DeepSeekFastModel:      true,
			cfg.DeepSeekSmartModel:     true,
			cfg.DeepSeekReasoningModel: true,
		}
		for m := range models {
			deepseekPlugin.DefineModel("deepseek", m, ai.ModelOptions{})
		}
	}

	if xaiPlugin != nil {
		models := map[string]bool{
			cfg.XAIFastModel:      true,
			cfg.XAISmartModel:     true,
			cfg.XAIReasoningModel: true,
		}
		for m := range models {
			xaiPlugin.DefineModel("xai", m, ai.ModelOptions{})
		}
	}

	// 3. Initialize ADK Session Service
	sessionService := session.InMemoryService()

	// 4. Register Flows with Config Injection
	flows, err := flow.RegisterFlows(ctx, g, sessionService, cfg)
	if err != nil {
		log.Fatalf("Failed to register flows: %v", err)
	}

	// 5. Gin Router Setup
	r := gin.Default()
	apiGroup := r.Group("/api")
	{
		apiGroup.POST("/architect", gin.WrapH(genkit.Handler(flows.Architect)))
		apiGroup.POST("/chat", gin.WrapH(genkit.Handler(flows.Chat)))
	}

	srv := &http.Server{
		Addr:    ":9005",
		Handler: r,
	}

	go func() {
		// Professional Startup Output with Dynamic Title
		providerTitle := strings.ToUpper(cfg.ActiveProvider)
		log.Printf("\n")
		log.Printf("==================================================\n")
		log.Printf("🤖 MULTI-VENDOR GENKIT API RUNNING [%s]\n", providerTitle)
		log.Printf("==================================================\n")
		log.Printf("Server: http://127.0.0.1:9005\n")
		log.Printf("Genkit UI: http://localhost:4000\n")
		log.Printf("==================================================\n")

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	<-ctx.Done()
	stop()
	log.Println("Shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}
