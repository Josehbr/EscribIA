package provider

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// LoadDotEnv loads environment variables from the first .env file found among the given paths.
// Variables already set in the environment are never overwritten.
// Supported syntax per line:
//
//	KEY=value
//	KEY="value with spaces"
//	KEY='value with spaces'
//	export KEY=value
//	# comment
func LoadDotEnv(paths ...string) error {
	for _, p := range paths {
		err := loadFile(p)
		if os.IsNotExist(err) {
			continue
		}
		return err
	}
	return nil
}

// DefaultDotEnvPaths returns the standard lookup order:
// .env in the current directory, then ~/.config/escribia/.env.
func DefaultDotEnvPaths() []string {
	paths := []string{".env"}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "escribia", ".env"))
	}
	return paths
}

func loadFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, value, ok := parseDotEnvLine(sc.Text())
		if !ok {
			continue
		}
		// Never overwrite a variable already set in the environment.
		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}
	return sc.Err()
}

func parseDotEnvLine(line string) (key, value string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}

	// Strip optional leading "export "
	if rest, found := strings.CutPrefix(line, "export "); found {
		line = strings.TrimSpace(rest)
	}

	idx := strings.IndexByte(line, '=')
	if idx <= 0 {
		return "", "", false
	}

	key = strings.TrimSpace(line[:idx])
	if !isValidKey(key) {
		return "", "", false
	}

	raw := strings.TrimSpace(line[idx+1:])
	value = unquote(raw)
	return key, value, true
}

// unquote strips a matching pair of " or ' and removes a trailing inline comment
// only when the value is not quoted.
func unquote(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') ||
			(s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	// Bare value: strip trailing inline comment (# preceded by whitespace)
	if i := strings.Index(s, " #"); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	return s
}

// isValidKey accepts keys made of letters, digits, and underscores.
func isValidKey(key string) bool {
	if key == "" {
		return false
	}
	for _, r := range key {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			return false
		}
	}
	return true
}
