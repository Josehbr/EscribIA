package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeDDGResponse(abstract string, topics []string) string {
	type topic struct {
		Text string `json:"Text"`
	}
	ts := make([]topic, len(topics))
	for i, t := range topics {
		ts[i] = topic{Text: t}
	}
	data, _ := json.Marshal(struct {
		AbstractText  string  `json:"AbstractText"`
		RelatedTopics []topic `json:"RelatedTopics"`
	}{AbstractText: abstract, RelatedTopics: ts})
	return string(data)
}

func newTestWebSearch(t *testing.T, handler http.HandlerFunc) *WebSearchTool {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &WebSearchTool{client: &http.Client{
		Transport: &urlRewriteTransport{base: srv.URL, inner: srv.Client().Transport},
	}}
}

// urlRewriteTransport redirects all requests to a local test server, preserving query params.
type urlRewriteTransport struct {
	base  string
	inner http.RoundTripper
}

func (u *urlRewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req2 := req.Clone(req.Context())
	req2.URL.Scheme = "http"
	req2.URL.Host = req.URL.Query().Get("_host") // not used — just rewrite host
	// Replace host with test server
	req2.URL.Host = ""
	target := u.base + "?" + req.URL.RawQuery
	parsed, _ := req.URL.Parse(target)
	req2.URL = parsed
	if u.inner != nil {
		return u.inner.RoundTrip(req2)
	}
	return http.DefaultTransport.RoundTrip(req2)
}

func input(query string) json.RawMessage {
	b, _ := json.Marshal(map[string]string{"query": query})
	return b
}

func TestWebSearchFullResponse(t *testing.T) {
	t.Parallel()
	tool := newTestWebSearch(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(makeDDGResponse("Go é uma linguagem compilada.", []string{"Tópico 1", "Tópico 2"})))
	})

	result, err := tool.Execute(context.Background(), input("golang"))
	require.NoError(t, err)
	assert.False(t, result.IsError)
	assert.Contains(t, result.Content, "Go é uma linguagem compilada.")
	assert.Contains(t, result.Content, "Tópico 1")
}

func TestWebSearchAbstractEmpty(t *testing.T) {
	t.Parallel()
	tool := newTestWebSearch(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(makeDDGResponse("", []string{"Resultado A", "Resultado B"})))
	})

	result, err := tool.Execute(context.Background(), input("xyzzy"))
	require.NoError(t, err)
	assert.False(t, result.IsError)
	assert.Contains(t, result.Content, "Resultado A")
}

func TestWebSearchBothEmpty(t *testing.T) {
	t.Parallel()
	tool := newTestWebSearch(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(makeDDGResponse("", nil)))
	})

	result, err := tool.Execute(context.Background(), input("xyzzy"))
	require.NoError(t, err)
	assert.Contains(t, result.Content, "Nenhum resultado")
}

func TestWebSearchHTTPError(t *testing.T) {
	t.Parallel()
	tool := newTestWebSearch(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	result, err := tool.Execute(context.Background(), input("query"))
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assert.Contains(t, result.Error, "500")
}

func TestWebSearchInvalidJSON(t *testing.T) {
	t.Parallel()
	tool := newTestWebSearch(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{ invalid json }"))
	})

	result, err := tool.Execute(context.Background(), input("query"))
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assert.Contains(t, result.Error, "inválida")
}

func TestWebSearchEmptyQuery(t *testing.T) {
	t.Parallel()
	tool := NewWebSearchTool()
	result, err := tool.Execute(context.Background(), input(""))
	require.NoError(t, err)
	assert.True(t, result.IsError)
	assert.Contains(t, result.Error, "obrigatório")
}

func TestWebSearchInvalidInput(t *testing.T) {
	t.Parallel()
	tool := NewWebSearchTool()
	_, err := tool.Execute(context.Background(), json.RawMessage("not json"))
	assert.Error(t, err)
}

func TestWebSearchMetadata(t *testing.T) {
	t.Parallel()
	tool := NewWebSearchTool()
	assert.Equal(t, "WebSearch", tool.Name())
	assert.True(t, tool.IsReadOnly())
	assert.True(t, tool.IsConcurrencySafe())
	assert.NotEmpty(t, tool.Description())
	assert.NotNil(t, tool.InputSchema())
}

func TestWebSearchLimitsTopics(t *testing.T) {
	t.Parallel()
	topics := []string{"A", "B", "C", "D", "E", "F", "G"}
	tool := newTestWebSearch(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(makeDDGResponse("", topics)))
	})

	result, err := tool.Execute(context.Background(), input("query"))
	require.NoError(t, err)
	// At most 5 topics → "F" and "G" should not appear
	assert.NotContains(t, result.Content, "• F")
	assert.NotContains(t, result.Content, "• G")
}
