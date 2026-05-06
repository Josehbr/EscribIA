package session

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/Josehbr/EscribIA/internal/provider"
)

// PersistedMessage is one line of the JSONL session file.
type PersistedMessage struct {
	Timestamp time.Time `json:"ts"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Phase     string    `json:"phase,omitempty"`
}

// Storage appends and loads chat messages from a JSONL file.
type Storage struct {
	path string
}

// NewStorage creates (or opens) a session file at sessionsDir/<sessionID>.jsonl.
// sessionID is sanitized to prevent path traversal.
func NewStorage(sessionID string) (*Storage, error) {
	dir := sessionsDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("criar diretório de sessões: %w", err)
	}
	return &Storage{path: filepath.Join(dir, sanitizeSessionID(sessionID)+".jsonl")}, nil
}

// sanitizeSessionID replaces any character that is not alphanumeric, dash, or underscore with '_'.
// This prevents path traversal if the team ID contains '/' or '..' sequences.
func sanitizeSessionID(id string) string {
	var sb strings.Builder
	for _, r := range id {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			sb.WriteRune(r)
		} else {
			sb.WriteRune('_')
		}
	}
	if sb.Len() == 0 {
		return "session"
	}
	return sb.String()
}

// Append writes one message to the session file.
func (s *Storage) Append(msg provider.ChatMessage, phase string) error {
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("abrir arquivo de sessão: %w", err)
	}
	defer f.Close()

	pm := PersistedMessage{
		Timestamp: time.Now().UTC(),
		Role:      msg.Role,
		Content:   msg.Content,
		Phase:     phase,
	}
	return json.NewEncoder(f).Encode(pm)
}

// Load reads all messages from the session file. Malformed lines are skipped silently.
func (s *Storage) Load() ([]provider.ChatMessage, error) {
	f, err := os.Open(s.path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("abrir sessão: %w", err)
	}
	defer f.Close()

	var msgs []provider.ChatMessage
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var pm PersistedMessage
		if err := json.Unmarshal(sc.Bytes(), &pm); err != nil {
			continue // linha inválida — ignorada silenciosamente
		}
		msgs = append(msgs, provider.ChatMessage{Role: pm.Role, Content: pm.Content})
	}
	if err := sc.Err(); err != nil {
		return msgs, fmt.Errorf("ler sessão: %w", err)
	}
	return msgs, nil
}

func sessionsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}
	return filepath.Join(home, ".config", "escribia", "sessions")
}
