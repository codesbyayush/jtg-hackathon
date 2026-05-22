# Architecture Boundaries

This repo keeps incident orchestration complexity inside a few explicit seams:

- `pkg/types`: shared DTOs and enums only. No behavior.
- `pkg/incident`: state machine and timeline construction.
- `pkg/guardrails`: policy decisions for tool execution and approval requirements.
- `pkg/tools`: tool execution interface and registry.
- `pkg/db`: repository wrappers around generated sqlc code.
- `db/sqlc`: generated code only. Do not edit by hand.
- `services/*/internal/app`: use cases that compose shared packages and internal ports.
- `services/*/internal/ports`: interfaces owned by the service use cases.
- `services/*/internal/adapters`: HTTP, DB, LLM, vector, tool, and external system adapters.

## Orchestration Rules

- New incident states must be added to `pkg/types` and transitions must be defined in `pkg/incident`.
- Timeline entries should be created through `pkg/incident.TimelineBuilder`.
- Tool execution must go through `pkg/tools.Tool` and must be evaluated by `pkg/guardrails.Policy` first.
- High and critical risk actions must return a pending approval instead of executing directly.
- Persistence changes require migrations and query updates, then `make sqlc-generate`; never hand-edit `db/sqlc`.

## Current Orchestration Surface

- `POST /v1/intake/{type}` accepts live signals where `{type}` is one of `alert`, `log`, `metric`, `trace`, or `chat`.
- `POST /v1/incidents/{id}/actions` evaluates a requested action against guardrails. Low-risk actions execute through stub tools; high and critical risk actions return approval requests.
- `POST /v1/incidents/{id}/ask` remains the RCA path and can use timeline and RAG context.
