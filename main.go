// package main

// import (
// 	"context"
// 	"fmt"
// 	"log"
// 	"net/http"

// 	"github.com/firebase/genkit/go/ai"
// 	"github.com/firebase/genkit/go/genkit"
// 	"github.com/firebase/genkit/go/plugins/ollama"
// 	"github.com/firebase/genkit/go/plugins/server"
// )

// // --- DTOs untuk Chat Flow ---
// type ChatRequest struct {
// 	SessionID string        `json:"sessionId"`
// 	Message   string        `json:"message"`
// 	History   []*ai.Message `json:"history"`
// }

// type ChatResponse struct {
// 	Reply   string        `json:"reply"`
// 	History []*ai.Message `json:"history"`
// }

// func main() {
// 	ctx := context.Background()

// 	// 1. Koneksi ke Ubuntu AI Engine
// 	ollamaPlugin := &ollama.Ollama{
// 		ServerAddress: "http://192.168.1.18:11434",
// 	}
// 	g := genkit.Init(ctx, genkit.WithPlugins(ollamaPlugin))

// 	model := ollamaPlugin.DefineModel(g, ollama.ModelDefinition{
// 		Name: "llama3.2:1b",
// 		Type: "chat",
// 	}, nil)

// 	// ==========================================
// 	// 2. DEFINE FLOW 1: Architect (Single Task)
// 	// ==========================================
// 	architectFlow := genkit.DefineFlow(g, "architectFlow", func(ctx context.Context, input string) (string, error) {
// 		resp, err := genkit.Generate(ctx, g,
// 			ai.WithModel(model),
// 			ai.WithPrompt(fmt.Sprintf("Berikan saran komponen Clean Architecture untuk proyek: %s", input)),
// 		)
// 		if err != nil {
// 			return "", err
// 		}
// 		return resp.Text(), nil
// 	})

// 	// ==========================================
// 	// 3. DEFINE FLOW 2: Chat (Stateful via Client)
// 	// ==========================================
// 	chatFlow := genkit.DefineFlow(g, "chatFlow", func(ctx context.Context, input *ChatRequest) (*ChatResponse, error) {
// 		var messages []*ai.Message

// 		// Set System Prompt untuk sesi baru
// 		if len(input.History) == 0 {
// 			messages = append(messages, ai.NewSystemTextMessage("You are an AI assistant for Archipelago Hotels network management."))
// 		} else {
// 			messages = input.History
// 		}

// 		messages = append(messages, ai.NewUserTextMessage(input.Message))

// 		resp, err := genkit.Generate(ctx, g,
// 			ai.WithModel(model),
// 			ai.WithMessages(messages...),
// 		)
// 		if err != nil {
// 			return nil, err
// 		}

// 		messages = append(messages, resp.Message)

// 		return &ChatResponse{
// 			Reply:   resp.Text(),
// 			History: messages,
// 		}, nil
// 	})

// 	// ==========================================
// 	// 4. HTTP MULTIPLEXER (Go Native Routing)
// 	// ==========================================
// 	mux := http.NewServeMux()

// 	// Daftarkan kedua flow sebagai endpoint terpisah
// 	mux.HandleFunc("POST /architectFlow", genkit.Handler(architectFlow))
// 	mux.HandleFunc("POST /chatFlow", genkit.Handler(chatFlow))

// 	log.Println("Genkit Multi-Flow API running on http://127.0.0.1:3400")
// 	log.Println("Available Endpoints:")
// 	log.Println(" -> POST /architectFlow")
// 	log.Println(" -> POST /chatFlow")

// 	log.Fatal(server.Start(ctx, "127.0.0.1:3400", mux))
// }

package main

import (
	"context"
	"fmt"
	"log"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/ollama"
	"github.com/gin-gonic/gin"
)

// --- DTOs untuk Chat Flow ---
type ChatRequest struct {
	SessionID string        `json:"sessionId"`
	Message   string        `json:"message"`
	History   []*ai.Message `json:"history"`
}

type ChatResponse struct {
	Reply   string        `json:"reply"`
	History []*ai.Message `json:"history"`
}

func main() {
	ctx := context.Background()

	// 1. Koneksi ke Ubuntu AI Engine
	ollamaPlugin := &ollama.Ollama{
		ServerAddress: "http://192.168.1.18:11434",
	}
	g := genkit.Init(ctx, genkit.WithPlugins(ollamaPlugin))

	model := ollamaPlugin.DefineModel(g, ollama.ModelDefinition{
		Name: "llama3.2:1b",
		Type: "chat",
	}, nil)

	// ==========================================
	// 2. DEFINE FLOWS
	// ==========================================
	architectFlow := genkit.DefineFlow(g, "architectFlow", func(ctx context.Context, input string) (string, error) {
		resp, err := genkit.Generate(ctx, g,
			ai.WithModel(model),
			ai.WithPrompt(fmt.Sprintf("Suggest a Go backend Clean Architecture with Code example for: %s", input)),
		)
		if err != nil {
			return "", err
		}
		return resp.Text(), nil
	})

	chatFlow := genkit.DefineFlow(g, "chatFlow", func(ctx context.Context, input *ChatRequest) (*ChatResponse, error) {
		var messages []*ai.Message
		if len(input.History) == 0 {
			messages = append(messages, ai.NewSystemTextMessage("You are an AI assistant for Archipelago Hotels network management."))
		} else {
			messages = input.History
		}

		messages = append(messages, ai.NewUserTextMessage(input.Message))

		resp, err := genkit.Generate(ctx, g,
			ai.WithModel(model),
			ai.WithMessages(messages...),
		)
		if err != nil {
			return nil, err
		}

		messages = append(messages, resp.Message)
		return &ChatResponse{
			Reply:   resp.Text(),
			History: messages,
		}, nil
	})

	// ==========================================
	// 3. GIN ROUTER SETUP
	// ==========================================
	// Set Gin ke Release Mode untuk production (opsional)
	// gin.SetMode(gin.ReleaseMode)

	r := gin.Default()

	// (Opsional) Anda bisa menambahkan middleware kustom di sini
	// r.Use(MyCustomAuthMiddleware())

	// Grouping rute API agar rapi
	api := r.Group("/api")
	{
		// Gunakan gin.WrapH untuk membungkus genkit.Handler
		api.POST("/architect", gin.WrapH(genkit.Handler(architectFlow)))
		api.POST("/chat", gin.WrapH(genkit.Handler(chatFlow)))
	}

	// 4. JALANKAN SERVER GIN
	log.Println("Gin-Genkit API running on http://127.0.0.1:9005")
	if err := r.Run(":9005"); err != nil {
		log.Fatalf("Failed to run Gin server: %v", err)
	}
}
