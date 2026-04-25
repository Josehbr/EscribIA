package team

// TeamDefinition define um time de agentes
type TeamDefinition struct {
	ID              string                     `yaml:"id"`
	Name            string                     `yaml:"name"`
	Description     string                     `yaml:"description"`
	Icon            string                     `yaml:"icon"`
	DefaultProvider string                     `yaml:"default_provider"`
	DefaultModel    string                     `yaml:"default_model"`
	Phases          []PhaseDefinition          `yaml:"phases"`
	Agents          map[string]AgentDefinition `yaml:"agents"`
}

// PhaseDefinition define uma fase do time
type PhaseDefinition struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Agent       string `yaml:"agent"`
	AutoAdvance bool   `yaml:"auto_advance"`
}

// AgentDefinition define um agente no time
type AgentDefinition struct {
	Name         string   `yaml:"name"`
	Role         string   `yaml:"role"`
	Model        string   `yaml:"model"`
	Provider     string   `yaml:"provider"`
	MaxTurns     int      `yaml:"max_turns"`
	Tools        []string `yaml:"tools"`
	SystemPrompt string   `yaml:"system_prompt"`
}

// InitialQuestion define perguntas iniciais para contextualizacao
type InitialQuestion struct {
	Question string `yaml:"question"`
}
