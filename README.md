# Agentic-Q 🤖

**High-Performance Unified Agentic Framework**

Agentic-Q is a production-grade AI application built with a hybrid architecture that bridges the gap between **Firebase Genkit** and the **Google Agent Development Kit (ADK)** for Go. It provides a modular, vendor-neutral core designed for autonomous reasoning, stateful memory, and extreme observability.

---

## 🏗 Architecture: The "Hybrid" Advantage

This project eliminates redundancy by splitting responsibilities between two powerful frameworks:

*   **Firebase Genkit (The Shell):** Acts as the API Gateway and Observability engine. It handles Tracing, HTTP Routing (via Gin), and provides the Developer UI for testing.
*   **Google ADK (The Brain):** Manages the autonomous "Reasoning Loops" (ReAct), tool execution, and hierarchical multi-agent collaboration.
*   **The Bridge:** A custom lossless message converter ensures that complex agentic thoughts (tool calls, system instructions) are perfectly captured in Genkit’s trace timeline.

---

## 🌐 Vendor Lock-In Avoidance

Agentic-Q is designed for complete provider freedom. You can hot-swap between AI vendors by changing a single environment variable in your `.env` file.

### Supported Providers:
-   **Google AI:** Gemini 1.5 Pro / 2.0 Flash
-   **OpenAI:** GPT-4o / o1-preview
-   **Anthropic:** Claude 3.5 Sonnet / Opus
-   **DeepSeek:** v4-Pro / v4-Flash (Lossless integration)
-   **xAI:** Grok 4.20 Reasoning / Grok Beta
-   **Ollama:** Local Llama 3.2 (with Smart-Ping bottleneck prevention)

---

## 📊 Modular Model Leveling (Tiering)

Instead of hardcoding models, Agentic-Q uses a **Tier-Based Routing** system to maximize cost-efficiency:

1.  **TierReasoning (Advanced):** High-complexity analysis (e.g., Architecture suggestions).
2.  **TierSmart (Balanced):** Default for stateful chat and general reasoning.
3.  **TierFast (Economy):** Rapid classification and low-latency tasks.

---

## 📂 Project Structure

```text
agentic-q/
├── cmd/
│   ├── server/           # Main entry point (HTTP & Genkit Init)
│   └── config/           # Secure modular configuration
├── internal/
│   ├── agent/            # ADK Agent definitions (Brains)
│   ├── flow/             # Genkit Flow registry (API Handlers)
│   └── model/            # Router & Universal ADK-to-Genkit Bridge
├── docs/
│   └── API_GUIDE.md      # Detailed developer & curl documentation
├── .env                  # Multi-vendor control center (git-ignored)
└── go.mod                # Unified Go core
```

---

## 🚀 Quick Start

### 1. Prerequisites
- **Go 1.25+**
- **Genkit CLI:** `npm install -g genkit`
- **API Keys:** Provide at least one valid key in `.env` (Google, OpenAI, etc.)

### 2. Launch Developer UI
Run the following command to start the server with full tracing and a web-based playground:

```bash
genkit start -- go run cmd/server/main.go
```

### 3. API Usage (Standalone)
```bash
# Architect Flow (Concurrent Workers)
curl -X POST http://localhost:9005/api/architect -d '{"projectContext": "Hotel ERP"}'

# Chat Flow (Stateful reasoning)
curl -X POST http://localhost:9005/api/chat -d '{"message": "Hello!"}'
```

---

## 🛡 Security & Best Practices

-   **No Hardcoded Secrets:** All credentials are loaded via `godotenv` from `.env`.
-   **Effective Go:** Implements methodical goroutine pooling and graceful shutdowns to prevent leaks.
-   **Lossless Tracing:** Every tool call and internal "thought" is visualized in Genkit Traces for deep debugging.

---

## 📄 Documentation
For detailed API schemas, concurrency design, and provider-specific setup, see the **[API Guide](./docs/API_GUIDE.md)**.
