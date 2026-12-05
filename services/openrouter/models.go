package openrouter

type ModelID string

const (
	GPT54Mini         ModelID = "openai/gpt-5.4-mini"
	Gemini35FlashLite ModelID = "google/gemini-3.5-flash-lite"
	ClaudeSonnet55    ModelID = "anthropic/claude-sonnet-5.5"

	DefaultModel = GPT54Mini
)

type Model struct {
	ID   ModelID `json:"id"`
	Name string  `json:"name"`
}

func ApprovedModels() []Model {
	return []Model{
		{ID: GPT54Mini, Name: "GPT-5.4 Mini"},
		{ID: Gemini35FlashLite, Name: "Gemini 3.5 Flash Lite"},
		{ID: ClaudeSonnet55, Name: "Claude Sonnet 5.5"},
	}
}
