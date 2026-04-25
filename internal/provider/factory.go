package provider

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// FactoryConfig contem todas as configs para criar providers
type FactoryConfig struct {
	Providers       map[string]ProviderDefinition `yaml:"providers"`
	DefaultProvider string                        `yaml:"default_provider"`
}

// ProviderDefinition define um provider na config
type ProviderDefinition struct {
	Name          string            `yaml:"name"`
	BaseURL       string            `yaml:"base_url"`
	APIKey        string            `yaml:"api_key"`
	DefaultModel  string            `yaml:"default_model"`
	ContextWindow int               `yaml:"context_window,omitempty"`
	MaxOutput     int               `yaml:"max_output,omitempty"`
	Models        []ModelDefinition `yaml:"models,omitempty"`
}

// ModelDefinition define um modelo dentro de um provider
type ModelDefinition struct {
	ID            string `yaml:"id"`
	Name          string `yaml:"name"`
	ContextWindow int    `yaml:"context_window,omitempty"`
	MaxOutput     int    `yaml:"max_output,omitempty"`
}

// NewProvider creates a Provider from def, resolving API keys from env vars when the value is "${VAR}".
// Applies defaults: ContextWindow=128000, MaxOutput=4096 when zero.
// Example: p, err := NewProvider(ProviderDefinition{Name:"OpenRouter", BaseURL:"https://openrouter.ai/api/v1", APIKey:"${OPENROUTER_API_KEY}", DefaultModel:"claude-sonnet-4"})
func NewProvider(def ProviderDefinition) (Provider, error) {
	// Resolve API key de env var se necessario
	apiKey := def.APIKey
	if strings.HasPrefix(apiKey, "${") && strings.HasSuffix(apiKey, "}") {
		envVar := apiKey[2 : len(apiKey)-1]
		apiKey = os.Getenv(envVar)
		if apiKey == "" {
			return nil, fmt.Errorf("env var %s not set for provider %s", envVar, def.Name)
		}
	}

	// Defaults para context window e max output
	ctxWindow := def.ContextWindow
	if ctxWindow == 0 {
		ctxWindow = 128000
	}
	maxOutput := def.MaxOutput
	if maxOutput == 0 {
		maxOutput = 4096
	}

	return NewOpenAICompatProvider(OpenAICompatConfig{
		Name:          def.Name,
		BaseURL:       def.BaseURL,
		APIKey:        apiKey,
		DefaultModel:  def.DefaultModel,
		ContextWindow: ctxWindow,
		MaxOutput:     maxOutput,
	}), nil
}

// ResolveProvider picks a Provider using priority order:
// env ESCRIBIA_PROVIDER > agentProvider arg > FactoryConfig.DefaultProvider > "openrouter" fallback.
// ESCRIBIA_MODEL overrides the model when ESCRIBIA_PROVIDER is active.
// Example: p, err := ResolveProvider("studiolm", "", cfg)
func ResolveProvider(
	agentProvider string,
	agentModel string,
	factoryCfg FactoryConfig,
) (Provider, error) {
	// 1. Env var override
	if envProvider := os.Getenv("ESCRIBIA_PROVIDER"); envProvider != "" {
		def, ok := factoryCfg.Providers[envProvider]
		if ok {
			if envModel := os.Getenv("ESCRIBIA_MODEL"); envModel != "" {
				def.DefaultModel = envModel
			}
			return NewProvider(def)
		}
	}

	// 2. Config do agente
	if agentProvider != "" {
		def, ok := factoryCfg.Providers[agentProvider]
		if ok {
			if agentModel != "" && agentModel != "inherit" {
				def.DefaultModel = agentModel
			}
			return NewProvider(def)
		}
	}

	// 3. Config global default
	if factoryCfg.DefaultProvider != "" {
		def, ok := factoryCfg.Providers[factoryCfg.DefaultProvider]
		if ok {
			return NewProvider(def)
		}
	}

	// 4. Fallback: tenta openrouter
	if def, ok := factoryCfg.Providers["openrouter"]; ok {
		return NewProvider(def)
	}

	return nil, fmt.Errorf("no provider available: checked env ESCRIBIA_PROVIDER=%q, agentProvider=%q, default=%q, openrouter fallback", os.Getenv("ESCRIBIA_PROVIDER"), agentProvider, factoryCfg.DefaultProvider)
}

// LoadFactoryConfig loads provider definitions from configPath YAML.
// When configPath is empty, falls back to ~/.config/escribia/config.yaml.
// Returns the built-in defaults (OpenRouter + Studio LM) when the file is missing.
// Example: cfg, err := LoadFactoryConfig("") // uses ~/.config/escribia/config.yaml or defaults
func LoadFactoryConfig(configPath string) (FactoryConfig, error) {
	if configPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			// Sem home directory disponível — usa config padrão embutida
			return defaultFactoryConfig(), nil
		}
		configPath = filepath.Join(home, ".config", "escribia", "config.yaml")
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return defaultFactoryConfig(), nil
		}
		return FactoryConfig{}, fmt.Errorf("read config %s: %w", configPath, err)
	}

	var cfg FactoryConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return FactoryConfig{}, fmt.Errorf("parse config %s: %w", configPath, err)
	}

	if cfg.Providers == nil {
		cfg.Providers = make(map[string]ProviderDefinition)
	}

	return cfg, nil
}

// defaultFactoryConfig retorna a configuracao padrao com providers embutidos
func defaultFactoryConfig() FactoryConfig {
	return FactoryConfig{
		Providers: map[string]ProviderDefinition{
			"openrouter": {
				Name:          "OpenRouter",
				BaseURL:       "https://openrouter.ai/api/v1",
				APIKey:        "${OPENROUTER_API_KEY}",
				DefaultModel:  "anthropic/claude-sonnet-4",
				ContextWindow: 200000,
				MaxOutput:     8192,
			},
			"studiolm": {
				Name:          "Studio LM",
				BaseURL:       "http://localhost:1234/v1",
				APIKey:        "",
				DefaultModel:  "qwen2.5-72b",
				ContextWindow: 32768,
				MaxOutput:     4096,
			},
		},
		DefaultProvider: "openrouter",
	}
}
