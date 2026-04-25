package provider

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- NewProvider ---

func TestNewProviderBasic(t *testing.T) {
	def := ProviderDefinition{
		Name:         "TestProvider",
		BaseURL:      "https://api.test.com",
		APIKey:       "sk-test",
		DefaultModel: "model-x",
	}
	p, err := NewProvider(def)
	require.NoError(t, err)
	assert.NotNil(t, p)
	assert.Equal(t, "TestProvider", p.Name())
	assert.Equal(t, "model-x", p.Model())
}

func TestNewProviderDefaults(t *testing.T) {
	def := ProviderDefinition{
		Name:    "TestProvider",
		BaseURL: "https://api.test.com",
		APIKey:  "sk-test",
	}
	p, err := NewProvider(def)
	require.NoError(t, err)
	assert.Equal(t, 128000, p.ContextWindow())
	assert.Equal(t, 4096, p.MaxOutput())
}

func TestNewProviderCustomValues(t *testing.T) {
	def := ProviderDefinition{
		Name:          "TestProvider",
		BaseURL:       "https://api.test.com",
		APIKey:        "sk-test",
		ContextWindow: 32000,
		MaxOutput:     8000,
	}
	p, err := NewProvider(def)
	require.NoError(t, err)
	assert.Equal(t, 32000, p.ContextWindow())
	assert.Equal(t, 8000, p.MaxOutput())
}

func TestNewProviderEnvVarResolution(t *testing.T) {
	t.Setenv("TEST_PROVIDER_KEY", "sk-resolved-123")

	def := ProviderDefinition{
		Name:         "TestProvider",
		BaseURL:      "https://api.test.com",
		APIKey:       "${TEST_PROVIDER_KEY}",
		DefaultModel: "model-x",
	}
	p, err := NewProvider(def)
	require.NoError(t, err)
	assert.NotNil(t, p)
	assert.Equal(t, "TestProvider", p.Name())
}

func TestNewProviderEnvVarNotSet(t *testing.T) {
	os.Unsetenv("MISSING_API_KEY_XYZ")

	def := ProviderDefinition{
		Name:   "TestProvider",
		APIKey: "${MISSING_API_KEY_XYZ}",
	}
	_, err := NewProvider(def)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "MISSING_API_KEY_XYZ")
	assert.Contains(t, err.Error(), "not set")
}

func TestNewProviderNoEnvVarBraces(t *testing.T) {
	// API key sem ${} é usada diretamente
	def := ProviderDefinition{
		Name:   "TestProvider",
		APIKey: "direct-key",
	}
	p, err := NewProvider(def)
	require.NoError(t, err)
	assert.NotNil(t, p)
}

// --- ResolveProvider ---

func TestResolveProviderEnvOverride(t *testing.T) {
	t.Setenv("ESCRIBIA_PROVIDER", "testprov")
	t.Setenv("OPENROUTER_API_KEY", "")

	cfg := FactoryConfig{
		Providers: map[string]ProviderDefinition{
			"testprov": {Name: "TestProv", BaseURL: "http://localhost", APIKey: "key", DefaultModel: "m"},
		},
		DefaultProvider: "testprov",
	}
	p, err := ResolveProvider("", "", cfg)
	require.NoError(t, err)
	assert.Equal(t, "TestProv", p.Name())
}

func TestResolveProviderEnvWithModel(t *testing.T) {
	t.Setenv("ESCRIBIA_PROVIDER", "testprov")
	t.Setenv("ESCRIBIA_MODEL", "custom-model")

	cfg := FactoryConfig{
		Providers: map[string]ProviderDefinition{
			"testprov": {Name: "TestProv", BaseURL: "http://localhost", APIKey: "key", DefaultModel: "original"},
		},
	}
	p, err := ResolveProvider("", "", cfg)
	require.NoError(t, err)
	assert.Equal(t, "custom-model", p.Model())
}

func TestResolveProviderAgentConfig(t *testing.T) {
	os.Unsetenv("ESCRIBIA_PROVIDER")

	cfg := FactoryConfig{
		Providers: map[string]ProviderDefinition{
			"agentprov": {Name: "AgentProv", BaseURL: "http://localhost", APIKey: "key", DefaultModel: "m"},
		},
	}
	p, err := ResolveProvider("agentprov", "", cfg)
	require.NoError(t, err)
	assert.Equal(t, "AgentProv", p.Name())
}

func TestResolveProviderAgentModelOverride(t *testing.T) {
	os.Unsetenv("ESCRIBIA_PROVIDER")

	cfg := FactoryConfig{
		Providers: map[string]ProviderDefinition{
			"prov": {Name: "Prov", BaseURL: "http://localhost", APIKey: "key", DefaultModel: "original"},
		},
	}
	p, err := ResolveProvider("prov", "override-model", cfg)
	require.NoError(t, err)
	assert.Equal(t, "override-model", p.Model())
}

func TestResolveProviderAgentModelInherit(t *testing.T) {
	os.Unsetenv("ESCRIBIA_PROVIDER")

	cfg := FactoryConfig{
		Providers: map[string]ProviderDefinition{
			"prov": {Name: "Prov", BaseURL: "http://localhost", APIKey: "key", DefaultModel: "original"},
		},
	}
	// "inherit" não deve sobrescrever o modelo padrão
	p, err := ResolveProvider("prov", "inherit", cfg)
	require.NoError(t, err)
	assert.Equal(t, "original", p.Model())
}

func TestResolveProviderDefault(t *testing.T) {
	os.Unsetenv("ESCRIBIA_PROVIDER")

	cfg := FactoryConfig{
		Providers: map[string]ProviderDefinition{
			"defprov": {Name: "DefProv", BaseURL: "http://localhost", APIKey: "key", DefaultModel: "m"},
		},
		DefaultProvider: "defprov",
	}
	p, err := ResolveProvider("", "", cfg)
	require.NoError(t, err)
	assert.Equal(t, "DefProv", p.Name())
}

func TestResolveProviderFallbackOpenRouter(t *testing.T) {
	os.Unsetenv("ESCRIBIA_PROVIDER")
	t.Setenv("OPENROUTER_API_KEY", "sk-test")

	cfg := FactoryConfig{
		Providers: map[string]ProviderDefinition{
			"openrouter": {Name: "OpenRouter", BaseURL: "https://openrouter.ai/api/v1", APIKey: "${OPENROUTER_API_KEY}", DefaultModel: "m"},
		},
	}
	// Sem DefaultProvider, cai para o fallback openrouter
	p, err := ResolveProvider("", "", cfg)
	require.NoError(t, err)
	assert.Equal(t, "OpenRouter", p.Name())
}

func TestResolveProviderNotAvailable(t *testing.T) {
	os.Unsetenv("ESCRIBIA_PROVIDER")

	cfg := FactoryConfig{
		Providers: map[string]ProviderDefinition{},
	}
	_, err := ResolveProvider("", "", cfg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no provider available")
}

// --- LoadFactoryConfig ---

func TestLoadFactoryConfigNotFound(t *testing.T) {
	// Arquivo que não existe retorna config padrão sem erro
	cfg, err := LoadFactoryConfig("/tmp/nao_existe_escribia_xyz_test.yaml")
	require.NoError(t, err)
	assert.NotEmpty(t, cfg.Providers)
	assert.NotEmpty(t, cfg.DefaultProvider)
}

func TestLoadFactoryConfigValid(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	yamlContent := `
providers:
  myprov:
    name: MyProvider
    base_url: http://localhost:8080
    api_key: sk-test
    default_model: my-model
    context_window: 32000
    max_output: 1024
default_provider: myprov
`
	require.NoError(t, os.WriteFile(configPath, []byte(yamlContent), 0644))

	cfg, err := LoadFactoryConfig(configPath)
	require.NoError(t, err)
	assert.Equal(t, "myprov", cfg.DefaultProvider)
	prov, ok := cfg.Providers["myprov"]
	require.True(t, ok)
	assert.Equal(t, "MyProvider", prov.Name)
	assert.Equal(t, "my-model", prov.DefaultModel)
	assert.Equal(t, 32000, prov.ContextWindow)
}

func TestLoadFactoryConfigInvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	require.NoError(t, os.WriteFile(configPath, []byte("{ invalid yaml :::"), 0644))

	_, err := LoadFactoryConfig(configPath)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse config")
}

func TestLoadFactoryConfigReadError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root ignora permissões de arquivo")
	}
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Cria arquivo e torna ilegível
	require.NoError(t, os.WriteFile(configPath, []byte("valid: yaml"), 0644))
	require.NoError(t, os.Chmod(configPath, 0000))
	defer os.Chmod(configPath, 0644)

	_, err := LoadFactoryConfig(configPath)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read config")
}

func TestLoadFactoryConfigNullProviders(t *testing.T) {
	// YAML válido com default_provider mas sem seção providers → providers map inicializado vazio
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	require.NoError(t, os.WriteFile(configPath, []byte("default_provider: openrouter\n"), 0644))

	cfg, err := LoadFactoryConfig(configPath)
	require.NoError(t, err)
	assert.NotNil(t, cfg.Providers, "Providers não deve ser nil mesmo sem seção no YAML")
	assert.Equal(t, "openrouter", cfg.DefaultProvider)
}

func TestDefaultFactoryConfig(t *testing.T) {
	cfg := defaultFactoryConfig()
	assert.NotEmpty(t, cfg.Providers)
	assert.Equal(t, "openrouter", cfg.DefaultProvider)

	or, ok := cfg.Providers["openrouter"]
	require.True(t, ok)
	assert.Equal(t, "OpenRouter", or.Name)
	assert.Contains(t, or.APIKey, "${OPENROUTER_API_KEY}")

	lm, ok := cfg.Providers["studiolm"]
	require.True(t, ok)
	assert.Equal(t, "Studio LM", lm.Name)
}

func TestLoadFactoryConfigEmptyPath(t *testing.T) {
	// configPath == "" → busca ~/.config/escribia/config.yaml (provavelmente não existe)
	// → retorna defaultFactoryConfig() sem erro, cobrindo o branch do UserHomeDir
	cfg, err := LoadFactoryConfig("")
	require.NoError(t, err)
	assert.NotEmpty(t, cfg.Providers)
}
