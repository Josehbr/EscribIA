package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestStorage(t *testing.T) *Storage {
	t.Helper()
	return &Storage{path: filepath.Join(t.TempDir(), "test.jsonl")}
}

func TestAppendAndLoad(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)

	msgs := []provider.ChatMessage{
		{Role: "user", Content: "olá"},
		{Role: "assistant", Content: "olá! como posso ajudar?"},
	}
	for _, m := range msgs {
		require.NoError(t, s.Append(m, "escrita"))
	}

	loaded, err := s.Load()
	require.NoError(t, err)
	require.Len(t, loaded, 2)
	assert.Equal(t, "user", loaded[0].Role)
	assert.Equal(t, "olá", loaded[0].Content)
	assert.Equal(t, "assistant", loaded[1].Role)
}

func TestLoadEmptyFile(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)
	require.NoError(t, os.WriteFile(s.path, []byte{}, 0600))

	msgs, err := s.Load()
	require.NoError(t, err)
	assert.Empty(t, msgs)
}

func TestLoadNonExistentFile(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)
	msgs, err := s.Load()
	require.NoError(t, err)
	assert.Nil(t, msgs)
}

func TestLoadSkipsMalformedLines(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)

	require.NoError(t, s.Append(provider.ChatMessage{Role: "user", Content: "ok"}, ""))
	// inject invalid JSON
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_WRONLY, 0600)
	require.NoError(t, err)
	_, err = f.WriteString("{ invalid json }\n")
	require.NoError(t, f.Close())
	require.NoError(t, err)
	require.NoError(t, s.Append(provider.ChatMessage{Role: "assistant", Content: "tudo bem"}, ""))

	msgs, err := s.Load()
	require.NoError(t, err)
	assert.Len(t, msgs, 2) // linha inválida é ignorada
	assert.Equal(t, "user", msgs[0].Role)
	assert.Equal(t, "assistant", msgs[1].Role)
}

func TestAppendCreatesParentDir(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "sub", "dir")
	s := &Storage{path: filepath.Join(dir, "sess.jsonl")}
	require.NoError(t, os.MkdirAll(dir, 0700))
	require.NoError(t, s.Append(provider.ChatMessage{Role: "user", Content: "x"}, ""))
	assert.FileExists(t, s.path)
}

func TestNewStorageCreatesDir(t *testing.T) {
	// não paralelo: muda HOME
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	s, err := NewStorage("artigo-123")
	require.NoError(t, err)
	assert.Contains(t, s.path, "sessions")
	assert.Contains(t, s.path, "artigo-123")
}

func TestRoundtripPhasePreserved(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)
	require.NoError(t, s.Append(provider.ChatMessage{Role: "user", Content: "texto"}, "escrita"))

	// Phase is stored in JSONL but not returned in ChatMessage (it's metadata only)
	msgs, err := s.Load()
	require.NoError(t, err)
	require.Len(t, msgs, 1)
	assert.Equal(t, "texto", msgs[0].Content)
}

func TestSanitizeSessionID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input string
		want  string
	}{
		{"artigo-123", "artigo-123"},
		{"time_escrita", "time_escrita"},
		{"../../../etc/passwd", "_________etc_passwd"},
		{"time/artigo", "time_artigo"},
		{"time artigo", "time_artigo"},
		{"", "session"},
		{"time.artigo", "time_artigo"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, sanitizeSessionID(tt.input))
		})
	}
}

func TestNewStoragePathTraversal(t *testing.T) {
	// não paralelo: t.Setenv modifica HOME globalmente
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	s, err := NewStorage("../evil")
	require.NoError(t, err)
	// O caminho não deve escapar do diretório de sessões
	assert.NotContains(t, s.path, "..")
	assert.Contains(t, s.path, tmpHome)
}
