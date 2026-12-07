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

// Runtime proof for turgs/rstar-issues#611: stdio MCP → Dispatcher → /api/v1 settings reads.

func TestMCPSettingsListLocationsAndPractitioners(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/api/v1/locations":
			if r.URL.Query().Get("search") != "main" {
				t.Fatalf("search %q", r.URL.Query().Get("search"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"locations": []any{map[string]any{"id": "loc1", "name": "Main"}}},
			})
		case "/api/v1/practitioners":
			if r.URL.Query().Get("location_id") != "loc1" {
				t.Fatalf("location_id %q", r.URL.Query().Get("location_id"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"practitioners": []any{map[string]any{"id": "u1"}}},
			})
		default:
			t.Fatalf("path %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	client := apiclient.New(srv.URL, "tok")
	client.HTTPClient = srv.Client()
	s, err := New(client, catalog.ProfileInfo{}, Config{
		ReadOnly: true,
		Domains:  []string{"settings"},
	})
	if err != nil {
		t.Fatal(err)
	}
	dom := s.Domains()[0]
	if len(dom.Actions) != 2 {
		t.Fatalf("settings actions: %+v", dom.Actions)
	}

	raw, _ := json.Marshal(map[string]any{"action": "list_locations", "params": map[string]any{"search": "main"}})
	res, err := s.handleTool(context.Background(), nil, dom, &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{Name: dom.Tool, Arguments: raw},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_locations: err=%v res=%+v", err, res)
	}
	text := res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(text, "loc1") && !strings.Contains(text, "Main") {
		t.Fatalf("payload %s", text)
	}

	raw, _ = json.Marshal(map[string]any{"action": "list_practitioners", "params": map[string]any{"location_id": "loc1"}})
	res, err = s.handleTool(context.Background(), nil, dom, &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{Name: dom.Tool, Arguments: raw},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_practitioners: err=%v res=%+v", err, res)
	}

	if len(paths) != 2 || paths[0] != "/api/v1/locations" || paths[1] != "/api/v1/practitioners" {
		t.Fatalf("paths %v", paths)
	}
}
