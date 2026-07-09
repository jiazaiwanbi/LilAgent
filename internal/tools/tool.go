package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
)

type Descriptor struct {
	Name        string
	Description string
}

type Tool interface {
	Descriptor() Descriptor
	Run(ctx context.Context, input json.RawMessage) (string, error)
}

type Registry struct {
	tools map[string]Tool
}

func NewRegistry(toolList ...Tool) *Registry {
	registry := &Registry{
		tools: make(map[string]Tool, len(toolList)),
	}

	for _, tool := range toolList {
		registry.tools[tool.Descriptor().Name] = tool
	}

	return registry
}

func (r *Registry) Describe() []Descriptor {
	descriptors := make([]Descriptor, 0, len(r.tools))
	for _, tool := range r.tools {
		descriptors = append(descriptors, tool.Descriptor())
	}

	sort.Slice(descriptors, func(i, j int) bool {
		return descriptors[i].Name < descriptors[j].Name
	})

	return descriptors
}

func (r *Registry) Execute(ctx context.Context, name string, input json.RawMessage) (string, error) {
	tool, ok := r.tools[name]
	if !ok {
		return "", fmt.Errorf("unknown tool %q", name)
	}

	return tool.Run(ctx, input)
}
