package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/turgs/rstar-cli/internal/apiclient"
	"github.com/turgs/rstar-cli/internal/catalog"
)

// Runtime proof for turgs/rstar-issues#613: stdio MCP → Dispatcher → tax summary.

func TestMCPReportsListAvailableAndTaxSummary(t *testing.T) {
	var gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method %s", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"tax_summary": map[string]any{
					"from_date": "2026-01-01",
					"to_date":   "2026-01-31",
					"rows":      []any{map[string]any{"label": "GST", "tax_invoiced": 10.0}},
				},
			},
		})
	}))
	defer srv.Close()

	client := apiclient.New(srv.URL, "tok")
	client.HTTPClient = srv.Client()
	s, err := New(client, catalog.ProfileInfo{}, Config{
		ReadOnly: true,
		Domains:  []string{"reports"},
	})
	if err != nil {
		t.Fatal(err)
	}
	dom := s.Domains()[0]
	if len(dom.Actions) != 2 {
		t.Fatalf("reports actions: %+v", dom.Actions)
	}

	raw, _ := json.Marshal(map[string]any{"action": "list_available", "params": map[string]any{}})
	res, err := s.handleTool(context.Background(), nil, dom, &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{Name: dom.Tool, Arguments: raw},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_available: err=%v res=%+v", err, res)
	}
	text := res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(text, "tax_summary") {
		t.Fatalf("payload %s", text)
	}

	raw, _ = json.Marshal(map[string]any{
		"action": "tax_summary",
		"params": map[string]any{
			"from_date":      "2026-01-01",
			"to_date":        "2026-01-31",
			"include_detail": true,
		},
	})
	res, err = s.handleTool(context.Background(), nil, dom, &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{Name: dom.Tool, Arguments: raw},
	})
	if err != nil || res.IsError {
		t.Fatalf("tax_summary: err=%v res=%+v", err, res)
	}
	if gotPath != "/api/v1/reports/tax_summary" {
		t.Fatalf("path %s", gotPath)
	}
	if !strings.Contains(gotQuery, "from_date=2026-01-01") ||
		!strings.Contains(gotQuery, "include_detail=true") {
		t.Fatalf("query %q", gotQuery)
	}
	text = res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(text, "GST") {
		t.Fatalf("payload %s", text)
	}
}
