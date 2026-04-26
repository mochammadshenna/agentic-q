package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// AppConfig holds the application configuration for multi-vendor model support.
type AppConfig struct {
	GoogleAPIKey    string
	OpenAIAPIKey    string
	AnthropicAPIKey string
	DeepSeekAPIKey  string
	XAIAPIKey       string
	OllamaAddress   string

	// Active provider selection
	ActiveProvider string

	// Modular Model Configuration by Tier
	GoogleFastModel      string
	GoogleSmartModel     string
	GoogleReasoningModel string

	OpenAIFastModel      string
	OpenAISmartModel     string
	OpenAIReasoningModel string

	AnthropicFastModel      string
	AnthropicSmartModel     string
	AnthropicReasoningModel string

	DeepSeekFastModel      string
	DeepSeekSmartModel     string
	DeepSeekReasoningModel string

	XAIFastModel      string
	XAISmartModel     string
	XAIReasoningModel string

	OllamaFastModel      string
	OllamaSmartModel     string
	OllamaReasoningModel string
}

// cleanEnv strips whitespace and surrounding quotes from environment variables.
func cleanEnv(val string) string {
	val = strings.TrimSpace(val)
	val = strings.TrimPrefix(val, "\"")
	val = strings.TrimSuffix(val, "\"")
	val = strings.TrimPrefix(val, "'")
	val = strings.TrimSuffix(val, "'")
	return val
}

func getEnvOrDefault(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		cleaned := cleanEnv(value)
		if cleaned != "" {
			return cleaned
		}
	}
	return fallback
}

// LoadConfig initializes the multi-vendor and multi-model configuration.
func LoadConfig() *AppConfig {
	// Attempt to load .env file. Check both current dir and parent dir
	// to account for "go run cmd/server/main.go" working directory issues.
	err := godotenv.Load(".env")
	if err != nil {
		_ = godotenv.Load("../.env")
		_ = godotenv.Load("../../.env")
	}

	cfg := &AppConfig{
		GoogleAPIKey:    cleanEnv(os.Getenv("GOOGLE_API_KEY")),
		OpenAIAPIKey:    cleanEnv(os.Getenv("OPENAI_API_KEY")),
		AnthropicAPIKey: cleanEnv(os.Getenv("ANTHROPIC_API_KEY")),
		DeepSeekAPIKey:  cleanEnv(os.Getenv("DEEPSEEK_API_KEY")),
		XAIAPIKey:       cleanEnv(os.Getenv("XAI_API_KEY")),
		OllamaAddress:   cleanEnv(os.Getenv("OLLAMA_ADDRESS")),

		ActiveProvider: getEnvOrDefault("ACTIVE_PROVIDER", "google"),

		// Google AI Defaults
		GoogleFastModel:      getEnvOrDefault("GOOGLE_FAST_MODEL", "gemini-1.5-flash"),
		GoogleSmartModel:     getEnvOrDefault("GOOGLE_SMART_MODEL", "gemini-2.0-flash"),
		GoogleReasoningModel: getEnvOrDefault("GOOGLE_REASONING_MODEL", "gemini-1.5-pro"),

		// OpenAI Defaults
		OpenAIFastModel:      getEnvOrDefault("OPENAI_FAST_MODEL", "gpt-4o-mini"),
		OpenAISmartModel:     getEnvOrDefault("OPENAI_SMART_MODEL", "gpt-4o"),
		OpenAIReasoningModel: getEnvOrDefault("OPENAI_REASONING_MODEL", "o1-preview"),

		// Anthropic Defaults
		AnthropicFastModel:      getEnvOrDefault("ANTHROPIC_FAST_MODEL", "claude-3-5-haiku-latest"),
		AnthropicSmartModel:     getEnvOrDefault("ANTHROPIC_SMART_MODEL", "claude-3-5-sonnet-latest"),
		AnthropicReasoningModel: getEnvOrDefault("ANTHROPIC_REASONING_MODEL", "claude-3-opus-latest"),

		// DeepSeek Defaults
		DeepSeekFastModel:      getEnvOrDefault("DEEPSEEK_FAST_MODEL", "deepseek-v4-flash"),
		DeepSeekSmartModel:     getEnvOrDefault("DEEPSEEK_SMART_MODEL", "deepseek-v4-pro"),
		DeepSeekReasoningModel: getEnvOrDefault("DEEPSEEK_REASONING_MODEL", "deepseek-v4-pro"),

		// xAI Defaults
		XAIFastModel:      getEnvOrDefault("XAI_FAST_MODEL", "grok-beta"),
		XAISmartModel:     getEnvOrDefault("XAI_SMART_MODEL", "grok-beta"),
		XAIReasoningModel: getEnvOrDefault("XAI_REASONING_MODEL", "grok-4.20-reasoning"),

		// Ollama Defaults
		OllamaFastModel:      getEnvOrDefault("OLLAMA_FAST_MODEL", "llama3.2"),
		OllamaSmartModel:     getEnvOrDefault("OLLAMA_SMART_MODEL", "llama3.2"),
		OllamaReasoningModel: getEnvOrDefault("OLLAMA_REASONING_MODEL", "llama3.2"),
	}

	log.Printf("Configuration loaded successfully. Active Provider: %s\n", cfg.ActiveProvider)
	return cfg
}
