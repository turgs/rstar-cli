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
	"github.com/turgs/rstar-cli/internal/output"
)

// Runtime proof for turgs/rstar-issues#611: stdio MCP → Dispatcher → /api/v1 settings reads.

func TestMCPSettingsListLocationsAndPractitioners(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method %s", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		switch r.URL.Path {
		case "/api/v1/locations":
			if r.URL.Query().Get("search") != "main" {
				t.Errorf("search %q", r.URL.Query().Get("search"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"locations": []any{map[string]any{"id": "loc1", "name": "Main"}}},
			})
		case "/api/v1/practitioners":
			if r.URL.Query().Get("location_id") != "loc1" {
				t.Errorf("location_id %q", r.URL.Query().Get("location_id"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"practitioners": []any{map[string]any{"id": "u1"}}},
			})
		default:
			t.Errorf("path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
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
	if !strings.Contains(text, "loc1") || !strings.Contains(text, "Main") {
		t.Fatalf("payload %s", text)
	}

	raw, _ = json.Marshal(map[string]any{"action": "list_practitioners", "params": map[string]any{"location_id": "loc1"}})
	res, err = s.handleTool(context.Background(), nil, dom, &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{Name: dom.Tool, Arguments: raw},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_practitioners: err=%v res=%+v", err, res)
	}

	text = res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(text, "u1") {
		t.Fatalf("payload %s", text)
	}
}

func TestMCPSettingsRejectedToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/practitioners" ||
			r.Header.Get("Authorization") != "Bearer rejected-token" {
			t.Errorf("unexpected settings request: %s %s", r.Method, r.URL)
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"errors":[{"field":"base","message":"Invalid API key"}]}`))
	}))
	defer srv.Close()

	client := apiclient.New(srv.URL, "rejected-token")
	client.HTTPClient = srv.Client()
	s, err := New(client, catalog.ProfileInfo{}, Config{ReadOnly: true, Domains: []string{"settings"}})
	if err != nil {
		t.Fatal(err)
	}
	dom := s.Domains()[0]
	res, err := s.handleTool(context.Background(), nil, dom, &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{Name: dom.Tool, Arguments: []byte(`{"action":"list_practitioners"}`)},
	})
	if err != nil || !res.IsError {
		t.Fatalf("expected MCP tool error, err=%v res=%+v", err, res)
	}
	var env output.Envelope
	if err := json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &env); err != nil {
		t.Fatal(err)
	}
	if env.OK || env.Data != nil || env.Error == nil ||
		env.Error.Code != output.CodeAuth || env.Error.HTTPStatus != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized envelope without data, got %+v", env)
	}
}
