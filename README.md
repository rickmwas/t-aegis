<div align="center">
  <h1>t-aegis</h1>
  <p><strong>Security, observability, and governance for Agentic AI.</strong></p>
  <div>
    <a href="https://opensource.org/licenses/Apache-2.0">
      <img src="https://img.shields.io/badge/License-Apache2.0-brightgreen.svg?style=flat" alt="License: Apache 2.0">
    </a>
  </div>
</div>

---

**t-aegis** is an AI-native proxy built on [MCP](https://modelcontextprotocol.io/introduction) and [A2A](https://developers.googleblog.com/en/a2a-a-new-era-of-agent-interoperability/) protocols that provides drop-in security, observability, and governance for agent-to-LLM, agent-to-tool, and agent-to-agent communication across any framework and environment.

<br>
<div align="center">
  <img alt="t-aegis architecture" src="img/architecture.svg" width="800">
</div>
<br>

## Key Features

- **LLM Gateway**<br>
  Route traffic to major LLM providers (OpenAI, Anthropic, Gemini, Bedrock, and more) through a unified OpenAI-compatible API with budget and spend controls, prompt enrichment, load balancing, and failover.

- **MCP Gateway**<br>
  Connect LLMs to tools and external data sources via MCP with tool federation, stdio/HTTP/SSE/Streamable HTTP transports, OpenAPI integration, and OAuth authentication.

- **A2A Gateway**<br>
  Enable secure agent-to-agent communication using A2A, with capability discovery, modality negotiation, and task collaboration.

- **Inference Routing**<br>
  Intelligent routing to self-hosted models using Kubernetes Inference Gateway extensions, with decisions based on GPU utilization, KV cache, LoRA adapters, and queue depth.

- **Guardrails**<br>
  Multi-layered content filtering with regex, OpenAI moderation, AWS Bedrock Guardrails, Google Model Armor, and custom webhooks.

- **Security & Observability**<br>
  Auth (JWT, API keys, OAuth), fine-grained RBAC with CEL policy engine, rate limiting, TLS, and OpenTelemetry metrics/logs/tracing.

## Built-in UI

`t-aegis` includes a built-in web UI for exploring and managing agent-to-agent and agent-to-tool connections:

<div align="center">
  <img alt="t-aegis UI" src="img/UI-homepage.png">
</div>

## Building from Source

```bash
# Rust data plane (t-aegis binary)
cargo build -p agentgateway-app

# Web UI
cd ui && npm install && npm run build

# Go Kubernetes controller
go build ./controller/cmd/agentgateway
```

## Contributing & Issues

Open an issue or pull request in [rickmwas/t-aegis](https://github.com/rickmwas/t-aegis/issues).

---

<sub>Based on <a href="https://github.com/agentgateway/agentgateway">agentgateway</a>, licensed under the <a href="LICENSE">Apache License 2.0</a>.</sub>
