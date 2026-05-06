package team

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// UserTeamsDir returns the path to the user-level teams directory.
func UserTeamsDir() string {
	return filepath.Join(configDir(), "teams")
}

// RegisterFromDir loads a team from a directory-based definition, validates it,
// and saves it as a YAML file in userDir. Returns the registered file path.
// Pass an empty userDir to use the default (~/.config/escribia/teams/).
func RegisterFromDir(sourcePath, userDir string) (string, error) {
	if userDir == "" {
		userDir = UserTeamsDir()
	}

	def, err := LoadFromDir(sourcePath)
	if err != nil {
		return "", err
	}

	if errs := ValidateTeamDir(def); len(errs) > 0 {
		msg := "validação falhou:"
		for _, e := range errs {
			msg += "\n  ❌ " + e
		}
		return "", fmt.Errorf("%s", msg)
	}

	data, err := yaml.Marshal(def)
	if err != nil {
		return "", fmt.Errorf("serializar time: %w", err)
	}

	if err := os.MkdirAll(userDir, 0700); err != nil {
		return "", fmt.Errorf("criar diretório de times: %w", err)
	}

	destPath := filepath.Join(userDir, def.ID+".yaml")
	if err := os.WriteFile(destPath, data, 0600); err != nil {
		return "", fmt.Errorf("salvar time: %w", err)
	}

	return destPath, nil
}
