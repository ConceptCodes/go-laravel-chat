package services

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"app/agent"
)

func TestResearchSkillsProgressiveDisclosure(t *testing.T) {
	skills := loadResearchSkills()
	tools := append(skills.tools(), agent.Tool{
		Definition: agent.Definition{Name: "web_search"},
		Run: func(context.Context, json.RawMessage) (string, error) {
			return "search evidence", nil
		},
	})
	call := func(name, arguments string) agent.ToolCall {
		return agent.ToolCall{
			ID: name, Type: "function",
			Function: agent.FunctionCall{Name: name, Arguments: arguments},
		}
	}
	const instructions = "Identify the user's decision criteria"
	const reference = "Compare equivalent plans"
	step := 0
	research := agent.New(agent.Config{
		SystemPrompt: researchPrompt + skills.prompt(),
		Tools:        tools,
		Model: func(_ context.Context, request agent.ModelRequest) (agent.Message, error) {
			step++
			contains := func(text string) bool {
				return slices.ContainsFunc(request.Messages, func(message agent.Message) bool {
					return strings.Contains(message.Content, text)
				})
			}
			reply := agent.Message{Role: "assistant"}
			switch step {
			case 1:
				if !contains("compare-products") || contains(instructions) || contains(reference) {
					t.Fatal("initial request should include skill metadata only")
				}
				reply.ToolCalls = []agent.ToolCall{call("load_skill", `{"skill":"compare-products"}`)}
			case 2:
				if !contains(instructions) || contains(reference) {
					t.Fatal("loading the skill should disclose only its instructions")
				}
				reply.ToolCalls = []agent.ToolCall{
					call("read_skill_reference", `{"skill":"compare-products","reference":"pricing-checklist.md"}`),
					call("web_search", `{"query":"pricing"}`),
				}
			case 3:
				if !contains(reference) || !contains("search evidence") {
					t.Fatal("model should receive the requested reference and search evidence")
				}
				reply.Content = "Comparison"
			case 4:
				if contains(instructions) || contains(reference) || !contains("search evidence") {
					t.Fatal("follow-up should keep search evidence and drop skill content")
				}
				reply.Content = "Follow-up"
			default:
				t.Fatal("unexpected model call")
			}
			return reply, nil
		},
	})

	emit := func(agent.Event) error { return nil }
	turn, err := research.Run(t.Context(), "test", nil, "Compare costs", emit)
	if err != nil {
		t.Fatal(err)
	}
	if len(turn) != 4 {
		t.Fatalf("expected user, search call, search result and answer, got %+v", turn)
	}
	if len(turn[1].ToolCalls) != 1 || turn[1].ToolCalls[0].ID != turn[2].ToolCallID {
		t.Fatalf("search call and result were not kept together: %+v", turn)
	}
	if _, err := research.Run(t.Context(), "test", turn, "Thanks", emit); err != nil {
		t.Fatal(err)
	}
}

func TestResearchSkillReferenceRejectsUnknownNames(t *testing.T) {
	skills := loadResearchSkills()
	if _, err := skills.reference(t.Context(), json.RawMessage(
		`{"skill":"compare-products","reference":"../SKILL.md"}`,
	)); err == nil {
		t.Fatal("expected unregistered reference to be rejected")
	}
}
