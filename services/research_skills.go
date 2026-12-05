package services

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"path"
	"strings"

	"go.yaml.in/yaml/v3"

	"app/agent"
)

//go:embed skills/*/SKILL.md skills/*/references/*.md
var researchSkillFiles embed.FS

type researchSkill struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	body        string
	references  map[string]string
}

type researchSkills []researchSkill

func loadResearchSkills() researchSkills {
	files, err := fs.Glob(researchSkillFiles, "skills/*/SKILL.md")
	if err != nil {
		panic(err)
	}

	skills := make(researchSkills, 0, len(files))
	for _, file := range files {
		content, err := researchSkillFiles.ReadFile(file)
		if err != nil {
			panic(err)
		}
		frontmatter, ok := strings.CutPrefix(string(content), "---\n")
		metadata, body, closed := strings.Cut(frontmatter, "\n---\n")
		if !ok || !closed {
			panic(fmt.Errorf("%s: missing skill frontmatter", file))
		}
		skill := researchSkill{body: strings.TrimSpace(body), references: make(map[string]string)}
		if err := yaml.Unmarshal([]byte(metadata), &skill); err != nil {
			panic(fmt.Errorf("%s: %w", file, err))
		}
		dir := path.Dir(file)
		validMetadata := skill.Name == path.Base(dir) && strings.TrimSpace(skill.Description) != ""
		if !validMetadata || skill.body == "" {
			panic(fmt.Errorf("%s: invalid skill name, description or body", file))
		}

		references, err := fs.Glob(researchSkillFiles, dir+"/references/*.md")
		if err != nil {
			panic(err)
		}
		for _, reference := range references {
			content, err := researchSkillFiles.ReadFile(reference)
			if err != nil {
				panic(err)
			}
			skill.references[path.Base(reference)] = string(content)
		}
		skills = append(skills, skill)
	}
	return skills
}

func (skills researchSkills) prompt() string {
	var prompt strings.Builder
	prompt.WriteString("\n\nBefore answering or using web_search, check whether the user's request matches an available skill. " +
		"If it does, your first action must be to call load_skill for that skill and read its instructions. " +
		"If no skill applies, proceed directly.\n\nAvailable skills:\n")
	for _, skill := range skills {
		fmt.Fprintf(&prompt, "- %s: %s\n", skill.Name, skill.Description)
	}
	prompt.WriteString("Read only the references needed for the current request.")
	return prompt.String()
}

func (skills researchSkills) tools() []agent.Tool {
	return []agent.Tool{
		{
			Definition: agent.Definition{
				Name:        "load_skill",
				Description: "Load the full instructions for a skill listed in the system prompt.",
				Parameters: json.RawMessage(`{
					"type":"object","properties":{"skill":{"type":"string"}},
					"required":["skill"],"additionalProperties":false
				}`),
			},
			Run:      skills.load,
			TurnOnly: true,
		},
		{
			Definition: agent.Definition{
				Name:        "read_skill_reference",
				Description: "Read a named reference from a loaded skill when its instructions call for it.",
				Parameters: json.RawMessage(`{
					"type":"object","properties":{"skill":{"type":"string"},"reference":{"type":"string"}},
					"required":["skill","reference"],"additionalProperties":false
				}`),
			},
			Run:      skills.reference,
			TurnOnly: true,
		},
	}
}

func (skills researchSkills) load(ctx context.Context, raw json.RawMessage) (string, error) {
	var input struct {
		Skill string `json:"skill"`
	}
	if err := json.Unmarshal(raw, &input); err != nil {
		return "", err
	}
	for _, skill := range skills {
		if skill.Name == input.Skill {
			slog.InfoContext(ctx, "Loaded research skill", "skill", skill.Name)
			return skill.body, nil
		}
	}
	return "", fmt.Errorf("unknown skill")
}

func (skills researchSkills) reference(ctx context.Context, raw json.RawMessage) (string, error) {
	var input struct {
		Skill     string `json:"skill"`
		Reference string `json:"reference"`
	}
	if err := json.Unmarshal(raw, &input); err != nil {
		return "", err
	}
	for _, skill := range skills {
		if skill.Name != input.Skill {
			continue
		}
		if content, ok := skill.references[input.Reference]; ok {
			slog.InfoContext(ctx, "Loaded research skill reference", "skill", skill.Name, "reference", input.Reference)
			return content, nil
		}
		break
	}
	return "", fmt.Errorf("unknown skill reference")
}
