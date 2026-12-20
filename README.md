<div align="center">
  <h1>T-Aegis</h1>
  <p><strong>Free, open-source, self-hosted security, observability, and governance gateway for Agentic AI.</strong></p>
  <div>
    <a href="https://opensource.org/licenses/Apache-2.0">
      <img src="https://img.shields.io/badge/License-Apache_2.0-brightgreen.svg?style=flat" alt="License: Apache 2.0">
    </a>
  </div>
</div>

---

**T-Aegis** is a high-performance, self-hosted AI and agent gateway built on [MCP](https://modelcontextprotocol.io/introduction) and [A2A](https://developers.googleblog.com/en/a2a-a-new-era-of-agent-interoperability/) protocols. Run a single native binary or container on your own infrastructure to enforce zero-trust authentication, CEL authorization, guardrails, spend budgets, and OpenTelemetry visibility across agent-to-LLM, agent-to-tool, and agent-to-agent traffic—with zero mandatory cloud accounts or subscriptions.

## Core Capabilities

- **Unified LLM Gateway** — Route traffic across OpenAI, Anthropic, Google Gemini, AWS Bedrock, Azure, Vertex AI, and local Ollama/vLLM models via an OpenAI-compatible endpoint with token/cost budgets, prompt enrichment, load balancing, and automatic failover.
- **MCP Tool Gateway** — Connect agents to external tools and data sources over stdio, SSE, Streamable HTTP, and OpenAPI with tool federation, OAuth/OIDC, and per-tool CEL access control.
- **A2A Agent Gateway** — Mediate secure agent-to-agent discovery, modality negotiation, and authenticated task handoffs.
- **Inference & Guardrails** — Multi-layered content filtering (regex, OpenAI Moderation, AWS Bedrock Guardrails, Google Model Armor, webhooks) and Kubernetes Inference Extension routing.
- **Local-First Persistence & Built-in Operator UI** — Ships with embedded SQLite (WAL) out of the box (optional PostgreSQL) and a built-in private Operator Web UI (`/ui/`) for managing models, MCP servers, policies, virtual API keys, budgets, and live request analytics.

## Quick Start (From Source)

```bash
# 1. Build the Operator Web UI
cd ui && pnpm install --frozen-lockfile && pnpm build && cd ..

# 2. Build the T-Aegis Rust gateway binary (embedding the UI)
cargo build --release -p taegis-app --features ui

# 3. Build the Kubernetes controller & taegisctl CLI (optional)
go build -o t-aegis-controller ./controller/cmd/t-aegis-controller
go build -o taegisctl ./controller/cmd/taegisctl
```

Launch `./target/release/t-aegis` to start the gateway with local SQLite persistence (`~/.config/t-aegis/data.db`) and open `http://127.0.0.1:4000/ui/` on your local machine.

## Documentation & Project Governance

- **Website & Docs:** [t-aegis.terraseptsolutions.com](https://t-aegis.terraseptsolutions.com)
- **Project Charter:** [docs/OPEN_SOURCE_PROJECT_CHARTER.md](docs/OPEN_SOURCE_PROJECT_CHARTER.md)
- **Technical Roadmap:** [docs/TECHNICAL_DELIVERY_ROADMAP.md](docs/TECHNICAL_DELIVERY_ROADMAP.md)
- **Architecture Decisions:** [docs/ARCHITECTURE_DECISIONS.md](docs/ARCHITECTURE_DECISIONS.md)
- **Contributing & Security:** [CONTRIBUTING.md](CONTRIBUTING.md) · [SECURITY.md](SECURITY.md)

## License & Stewardship

Stewarded by **Erick Mwangi** and **TerraSept Solutions**. Licensed under the [Apache License, Version 2.0](LICENSE); see [NOTICE](NOTICE) for third-party and upstream attribution notices.
