package tools

import (
	"context"
	"fmt"

	"ai-sre-platform/pkg/types"
)

type Tool interface {
	Name() string
	Execute(ctx context.Context, req types.ToolRequest) (types.ToolResult, error)
}

type Registry struct {
	tools map[string]Tool
}

func NewRegistry(tools ...Tool) Registry {
	r := Registry{tools: map[string]Tool{}}
	for _, tool := range tools {
		r.tools[tool.Name()] = tool
	}
	return r
}

func (r Registry) Execute(ctx context.Context, req types.ToolRequest) (types.ToolResult, error) {
	tool, ok := r.tools[req.Tool]
	if !ok {
		return types.ToolResult{}, fmt.Errorf("tool %q is not registered", req.Tool)
	}
	return tool.Execute(ctx, req)
}

type StubTool struct {
	name string
}

func NewStubTool(name string) StubTool {
	return StubTool{name: name}
}

func (t StubTool) Name() string {
	return t.name
}

func (t StubTool) Execute(_ context.Context, req types.ToolRequest) (types.ToolResult, error) {
	// TODO: replace with real adapters for observability, paging, tickets, and runbooks.
	return types.ToolResult{
		RequestID: req.ID,
		Tool:      req.Tool,
		Action:    req.Action,
		Output: map[string]any{
			"status": "stubbed",
			"input":  req.Input,
		},
	}, nil
}

func DefaultRegistry() Registry {
	return NewRegistry(
		NewStubTool("observability"),
		NewStubTool("pager"),
		NewStubTool("ticket"),
		NewStubTool("runbook"),
	)
}
