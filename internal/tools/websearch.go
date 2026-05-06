package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Josehbr/EscribIA/internal/provider"
)

const ddgURL = "https://api.duckduckgo.com/"

type WebSearchTool struct {
	client *http.Client
}

func NewWebSearchTool() *WebSearchTool {
	return newWebSearchToolWithClient(&http.Client{Timeout: 10 * time.Second})
}

func newWebSearchToolWithClient(c *http.Client) *WebSearchTool {
	return &WebSearchTool{client: c}
}

func (t *WebSearchTool) Name() string        { return "WebSearch" }
func (t *WebSearchTool) IsReadOnly() bool    { return true }
func (t *WebSearchTool) IsConcurrencySafe() bool { return true }

func (t *WebSearchTool) Description() string {
	return "Busca informações na web via DuckDuckGo. Retorna resumo e tópicos relacionados para uma query."
}

func (t *WebSearchTool) InputSchema() provider.JSONSchema {
	return provider.JSONSchema{
		"type": "object",
		"properties": map[string]interface{}{
			"query": map[string]interface{}{
				"type":        "string",
				"description": "Termo de busca",
			},
		},
		"required": []string{"query"},
	}
}

func (t *WebSearchTool) Execute(ctx context.Context, input json.RawMessage) (ToolResult, error) {
	var args struct {
		Query string `json:"query"`
	}
	if err := json.Unmarshal(input, &args); err != nil {
		return ToolResult{}, fmt.Errorf("input inválido: %w", err)
	}
	if args.Query == "" {
		return ToolResult{IsError: true, Error: "query é obrigatório"}, nil
	}

	q := url.Values{}
	q.Set("q", args.Query)
	q.Set("format", "json")
	q.Set("no_html", "1")
	q.Set("skip_disambig", "1")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ddgURL+"?"+q.Encode(), nil)
	if err != nil {
		return ToolResult{}, fmt.Errorf("criar request: %w", err)
	}
	req.Header.Set("User-Agent", "EscribIA/1.0")

	resp, err := t.client.Do(req)
	if err != nil {
		return ToolResult{IsError: true, Error: fmt.Sprintf("erro na busca: %v", err)}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ToolResult{IsError: true, Error: fmt.Sprintf("DuckDuckGo retornou HTTP %d", resp.StatusCode)}, nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return ToolResult{IsError: true, Error: fmt.Sprintf("ler resposta: %v", err)}, nil
	}

	var ddg struct {
		AbstractText  string `json:"AbstractText"`
		RelatedTopics []struct {
			Text string `json:"Text"`
		} `json:"RelatedTopics"`
	}
	if err := json.Unmarshal(body, &ddg); err != nil {
		return ToolResult{IsError: true, Error: "resposta inválida da API"}, nil
	}

	count := 0
	for _, topic := range ddg.RelatedTopics {
		if topic.Text != "" && count < 5 {
			count++
		}
	}
	if ddg.AbstractText == "" && count == 0 {
		return ToolResult{Content: "Nenhum resultado encontrado para: " + args.Query}, nil
	}

	var sb strings.Builder
	sb.WriteString("Busca: " + args.Query + "\n\n")
	if ddg.AbstractText != "" {
		sb.WriteString("Resumo: " + ddg.AbstractText + "\n\n")
	}
	written := 0
	for _, topic := range ddg.RelatedTopics {
		if topic.Text == "" || written >= 5 {
			break
		}
		sb.WriteString("• " + topic.Text + "\n")
		written++
	}
	return ToolResult{Content: sb.String()}, nil
}
