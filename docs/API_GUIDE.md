# Genkit + ADK Go: Multi-Vendor Architecture Guide

This project leverages a hybrid architecture combining the **Google Agent Development Kit (ADK)** for Go with **Firebase Genkit**. It implements a robust **Vendor Lock-In Avoidance** strategy and a **Modular Model Leveling System**.

---

## 🏗 Architecture Overview

The codebase is structured for production-grade multi-vendor support and extreme configurability:

-   **`cmd/config/config.go`**: Centralized configuration that drives model selection across all vendors.
-   **`internal/model/router.go`**: The **Data-Driven Model Router**. It dynamically resolves tiers (Fast, Smart, Reasoning) to specific model IDs based on the active provider's environment variables.
-   **`internal/model/adk_bridge.go`**: The **Universal Model Bridge**. It allows Google ADK agents to use ANY model supported by Genkit's unified plugin ecosystem.

---

## 🌐 Vendor Lock-In Avoidance

You can hot-swap between AI vendors by changing a single environment variable. No code changes are required to switch from Google to Anthropic or OpenAI.

### How to Switch Providers
Set the `ACTIVE_PROVIDER` in your `.env` file:

```env
ACTIVE_PROVIDER="google" # Options: google, openai, anthropic, deepseek, xai, ollama
```

### Supported API Keys
Provide the keys for the vendors you wish to enable:
```env
GOOGLE_API_KEY="..."
OPENAI_API_KEY="..."
ANTHROPIC_API_KEY="..."
DEEPSEEK_API_KEY="..."
XAI_API_KEY="..."
OLLAMA_ADDRESS="http://127.0.0.1:11434"
```

---

## 📊 Modular Model Leveling (Tiering)

The system maps logical "Tiers" to specific models. You can override these defaults in your `.env` to use the latest models (like DeepSeek v4 or Grok 4.20) as they are released.

### Default Tier Mapping
| Tier | Google AI | OpenAI | Anthropic | DeepSeek | xAI |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Reasoning** | Gemini 1.5 Pro | o1-preview | Claude 3 Opus | **DeepSeek v4 Pro** | **Grok 4.20 Reasoning** |
| **Smart** | Gemini 2.0 Flash | GPT-4o | Claude 3.5 Sonnet | DeepSeek v4 Pro | Grok Beta |
| **Fast** | Gemini 1.5 Flash | GPT-4o-mini | Claude 3.5 Haiku | DeepSeek v4 Flash | Grok Beta |

### Overriding Model IDs
To use a specific model version, add the corresponding override to your `.env`:

```env
# Example: Using DeepSeek v4
ACTIVE_PROVIDER="deepseek"
DEEPSEEK_SMART_MODEL="deepseek-v4-pro"
DEEPSEEK_REASONING_MODEL="deepseek-v4-pro"

# Example: Using latest xAI Grok
ACTIVE_PROVIDER="xai"
XAI_REASONING_MODEL="grok-4.20-reasoning"
```

---

## 🚀 Genkit Developer UI: Deep Dive

Start the UI with:
```bash
genkit start -- go run cmd/server/main.go
```

### Trace Inspection
In the **Traces** tab, you will see how the `ADKBridge` executes generation. The logs will automatically reflect which model was selected by the `Router` based on your configuration.

---

## 📡 API Reference (via `curl`)

### Architect Analysis (Uses `TierReasoning`)
```bash
curl -X POST http://127.0.0.1:9005/api/architect \
  -H "Content-Type: application/json" \
  -d '{
    "projectContext": "A distributed system for hotel inventory management."
  }'
```

### Stateful Chat (Uses `TierSmart`)
```bash
curl -X POST http://127.0.0.1:9005/api/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "Explain the current model tiering logic."
  }'
```
