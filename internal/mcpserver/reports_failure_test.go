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
	"github.com/turgs/rstar-cli/internal/output"
)

func TestMCPReportsRejectsNonBooleanDetail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("invalid include_detail reached the API with query %q", r.URL.RawQuery)
		_, _ = w.Write([]byte(`{"data":{"tax_summary":{"rows":[]}}}`))
	}))
	defer srv.Close()

	assertMCPReportsError(t, srv, `{"action":"tax_summary","params":{"include_detail":-1}}`, output.CodeUsage, 0)
}

func TestMCPReportsRejectedToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/reports/tax_summary" ||
			r.Header.Get("Authorization") != "Bearer rejected-token" {
			t.Errorf("unexpected report request: %s %s", r.Method, r.URL)
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"errors":[{"field":"base","message":"Invalid API key"}]}`))
	}))
	defer srv.Close()

	assertMCPReportsError(t, srv, `{"action":"tax_summary"}`, output.CodeAuth, http.StatusUnauthorized)
}

func assertMCPReportsError(t *testing.T, srv *httptest.Server, args, code string, status int) {
	t.Helper()
	client := apiclient.New(srv.URL, "rejected-token")
	client.HTTPClient = srv.Client()
	s, err := New(client, catalog.ProfileInfo{}, Config{ReadOnly: true, Domains: []string{"reports"}})
	if err != nil {
		t.Fatal(err)
	}
	dom := s.Domains()[0]
	res, err := s.handleTool(context.Background(), nil, dom, &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{Name: dom.Tool, Arguments: []byte(args)},
	})
	if err != nil || !res.IsError {
		t.Fatalf("expected MCP tool error, err=%v res=%+v", err, res)
	}
	var env output.Envelope
	if err := json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &env); err != nil {
		t.Fatal(err)
	}
	if env.OK || env.Data != nil || env.Error == nil || env.Error.Code != code || env.Error.HTTPStatus != status {
		t.Fatalf("expected %s (HTTP %d) without report data, got %s", code, status, res.Content[0].(*mcp.TextContent).Text)
	}
}
