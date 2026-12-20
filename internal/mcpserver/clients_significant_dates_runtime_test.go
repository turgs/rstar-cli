package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/turgs/rstar-cli/internal/apiclient"
	"github.com/turgs/rstar-cli/internal/catalog"
)

// Runtime proof for turgs/rstar-issues#807: stdio MCP → clients significant date reads.
func TestMCPClientsSignificantDatesReads(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/clients/c1/significant_dates":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"significant_dates": []any{map[string]any{"id": "sd1", "label": "Plan end"}},
				},
			})
		case "/api/v1/clients/c1/significant_dates/sd1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"significant_date": map[string]any{"id": "sd1", "label": "Plan end"},
				},
			})
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	client := apiclient.New(srv.URL, "tok")
	client.HTTPClient = srv.Client()
	s, err := New(client, catalog.ProfileInfo{}, Config{ReadOnly: true, Domains: []string{"clients"}})
	if err != nil {
		t.Fatal(err)
	}
	dom := s.Domains()[0]
	// list, search, show, significant_dates x2, session_counters x2, callouts x2
	if len(dom.Actions) != 9 {
		t.Fatalf("expected 9 readonly clients actions, got %d: %+v", len(dom.Actions), dom.Actions)
	}

	calls := []map[string]any{
		{"action": "list_significant_dates", "params": map[string]any{"client_id": "c1"}},
		{"action": "show_significant_date", "params": map[string]any{"client_id": "c1", "id": "sd1"}},
	}
	for _, call := range calls {
		raw, _ := json.Marshal(call)
		res, err := s.handleTool(context.Background(), nil, dom, &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{Name: dom.Tool, Arguments: raw},
		})
		if err != nil || res.IsError {
			t.Fatalf("%v: err=%v res=%+v", call["action"], err, res)
		}
	}
}
