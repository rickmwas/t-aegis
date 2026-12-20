# Trace span attributes

Attributes on the request span with `otelAttributeNames: latest`. An attribute is set only when the request has a value for it. The legacy name is emitted with `otelAttributeNames: legacy`, the default, and both with `duplicate`.

## Common

| Attribute | Legacy name | Condition |
| --- | --- | --- |
| `client.address` | — | — |
| `error.type` | — | — |
| `http.request.method` | — | — |
| `http.response.status_code` | — | — |
| `network.protocol.version` | — | — |
| `rpc.status_code` | `grpc.status` | — |
| `rpc.system.name` | — | — |
| `server.address` | — | — |
| `server.port` | — | — |
| `taegis.connection.id` | `connection.id` | Debug logging is enabled for the `request` target. |
| `taegis.endpoint` | `endpoint` | — |
| `taegis.gateway` | `gateway` | — |
| `taegis.group` | — | — |
| `taegis.inferencepool.selected_endpoint` | `inferencepool.selected_endpoint` | — |
| `taegis.jwt.sub` | `jwt.sub` | — |
| `taegis.listener` | `listener` | — |
| `taegis.protocol` | `protocol` | — |
| `taegis.reason` | `reason` | — |
| `taegis.request.id` | `request.id` | Debug logging is enabled for the `request` target. |
| `taegis.retry.attempt` | `retry.attempt` | — |
| `taegis.route` | `route` | — |
| `taegis.route_rule` | `route_rule` | — |
| `taegis.session` | — | — |
| `taegis.src.identity` | `src.identity` | — |
| `taegis.user` | — | — |
| `url.path` | — | — |
| `url.query` | — | — |
| `url.scheme` | — | — |

## LLM

| Attribute | Legacy name | Condition |
| --- | --- | --- |
| `gen_ai.embeddings.dimension.count` | — | — |
| `gen_ai.operation.name` | — | — |
| `gen_ai.provider.name` | — | — |
| `gen_ai.request.encoding_formats` | — | — |
| `gen_ai.request.frequency_penalty` | — | — |
| `gen_ai.request.max_tokens` | — | — |
| `gen_ai.request.model` | — | — |
| `gen_ai.request.presence_penalty` | — | — |
| `gen_ai.request.seed` | — | — |
| `gen_ai.request.temperature` | — | — |
| `gen_ai.request.top_p` | — | — |
| `gen_ai.response.finish_reasons` | — | — |
| `gen_ai.response.id` | — | — |
| `gen_ai.response.model` | — | — |
| `gen_ai.usage.audio.input_tokens` | `gen_ai.usage.input_audio_tokens` | — |
| `gen_ai.usage.audio.output_tokens` | `gen_ai.usage.output_audio_tokens` | — |
| `gen_ai.usage.cache_read.input_tokens` | — | — |
| `gen_ai.usage.cache_write.input_tokens` | `gen_ai.usage.cache_creation.input_tokens` | — |
| `gen_ai.usage.image.output_tokens` | `gen_ai.usage.output_image_tokens` | — |
| `gen_ai.usage.input_tokens` | — | — |
| `gen_ai.usage.output_tokens` | — | — |
| `gen_ai.usage.reasoning.output_tokens` | `gen_ai.usage.reasoning_tokens` | — |
| `taegis.ai.guardrails` | — | — |
| `taegis.ai.original_model` | — | — |
| `taegis.ai.time_per_output_token` | — | — |
| `taegis.ai.time_to_first_token` | — | — |
| `taegis.ai.usage.audio_seconds` | `gen_ai.usage.audio_seconds` | — |
| `taegis.ai.usage.cost.audio_duration` | — | — |
| `taegis.ai.usage.cost.cache_read` | — | — |
| `taegis.ai.usage.cost.cache_write` | — | — |
| `taegis.ai.usage.cost.cache_write_details.12h` | — | — |
| `taegis.ai.usage.cost.cache_write_details.1h` | — | — |
| `taegis.ai.usage.cost.input` | — | — |
| `taegis.ai.usage.cost.input_audio` | — | — |
| `taegis.ai.usage.cost.output` | — | — |
| `taegis.ai.usage.cost.output_audio` | — | — |
| `taegis.ai.usage.cost.pages` | — | — |
| `taegis.ai.usage.cost.reasoning` | — | — |
| `taegis.ai.usage.cost.total` | — | — |

## MCP

| Attribute | Legacy name | Condition |
| --- | --- | --- |
| `gen_ai.prompt.name` | — | — |
| `gen_ai.tool.name` | — | — |
| `mcp.method.name` | — | — |
| `mcp.resource.uri` | — | — |
| `mcp.session.id` | — | — |
| `taegis.mcp.error.code` | `mcp.error.code` | — |
| `taegis.mcp.error.message` | `mcp.error.message` | — |
| `taegis.mcp.resource.type` | `mcp.resource.type` | — |
| `taegis.mcp.target` | `mcp.target` | — |

## A2A

| Attribute | Legacy name | Condition |
| --- | --- | --- |
| `a2a.method.name` | `a2a.method` | — |
| `a2a.task.state` | — | — |
| `gen_ai.conversation.id` | `a2a.context.id` | — |
| `taegis.a2a.response.error_code` | `a2a.response.error_code` | — |
| `taegis.a2a.response.outcome` | `a2a.response.outcome` | — |
| `taegis.a2a.result.kind` | `a2a.result.kind` | — |

## Substrate

| Attribute | Legacy name | Condition |
| --- | --- | --- |
| `ate.actor.name` | — | — |
| `ate.actor.uid` | — | — |
| `ate.atespace` | — | — |
| `ate.router.resume` | — | — |
| `ate.router.route.duration` | — | — |
