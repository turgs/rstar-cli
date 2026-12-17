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

// Runtime proof for turgs/rstar-issues#808: stdio MCP → clients session counter reads.

func TestMCPClientsSessionCounterReads(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method %s", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		switch r.URL.Path {
		case "/api/v1/clients/cli1/session_counters":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"session_counters": []any{map[string]any{"id": "sc1", "label": "Pack A"}},
				},
			})
		case "/api/v1/clients/cli1/session_counters/sc1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"session_counter": map[string]any{
						"id": "sc1", "label": "Pack A",
						"recent_draws": []any{map[string]any{"engagement_id": "e1"}},
					},
				},
			})
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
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
	names := map[string]bool{}
	for _, a := range dom.Actions {
		names[a.Name] = true
		if !a.ReadOnly {
			t.Fatalf("write leaked in read-only MCP: %s", a.Name)
		}
	}
	for _, want := range []string{"list_session_counters", "show_session_counter"} {
		if !names[want] {
			t.Fatalf("missing action %s in %+v", want, names)
		}
	}

	raw, _ := json.Marshal(map[string]any{
		"action": "list_session_counters",
		"params": map[string]any{"client_id": "cli1"},
	})
	res, err := s.handleTool(context.Background(), nil, dom, &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{Name: dom.Tool, Arguments: raw},
	})
	if err != nil || res.IsError {
		t.Fatalf("list: err=%v res=%+v", err, res)
	}
	text := res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(text, "sc1") || !strings.Contains(text, "Pack A") {
		t.Fatalf("list payload %s", text)
	}

	raw, _ = json.Marshal(map[string]any{
		"action": "show_session_counter",
		"params": map[string]any{"client_id": "cli1", "id": "sc1"},
	})
	res, err = s.handleTool(context.Background(), nil, dom, &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{Name: dom.Tool, Arguments: raw},
	})
	if err != nil || res.IsError {
		t.Fatalf("show: err=%v res=%+v", err, res)
	}
	text = res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(text, "recent_draws") || !strings.Contains(text, "e1") {
		t.Fatalf("show payload %s", text)
	}
}

func TestMCPClientsSessionCounterRejectedToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/clients/cli1/session_counters/sc1" ||
			r.Header.Get("Authorization") != "Bearer rejected-token" {
			t.Errorf("unexpected session counter request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		http.Error(w, `{"errors":[{"field":"base","message":"Invalid API key"}]}`, http.StatusUnauthorized)
	}))
	defer srv.Close()

	client := apiclient.New(srv.URL, "rejected-token")
	client.HTTPClient = srv.Client()
	s, err := New(client, catalog.ProfileInfo{}, Config{ReadOnly: true, Domains: []string{"clients"}})
	if err != nil {
		t.Fatal(err)
	}
	dom := s.Domains()[0]
	res, err := s.handleTool(context.Background(), nil, dom, &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{
			Name:      dom.Tool,
			Arguments: []byte(`{"action":"show_session_counter","params":{"client_id":"cli1","id":"sc1"}}`),
		},
	})
	if err != nil || res == nil || !res.IsError {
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
