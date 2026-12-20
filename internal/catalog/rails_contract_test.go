package catalog

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/turgs/rstar-cli/internal/apiclient"
	"github.com/turgs/rstar-cli/internal/output"
)

// Behaviour tests against Rails-shaped HTTP. Sources:
//   ReceptionStar app/controllers/api/v1/clients_controller.rb
//   ReceptionStar app/views/api/v1/clients/*.json.jb
//   ReceptionStar test/integration/api/v1/clients_controller_test.rb
//   ReceptionStar config/routes/tenanted_api_routes.rb (member archive/unarchive/merge)

func TestDispatchListMatchesRailsIndex(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/clients" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("per_page") != "1" {
			t.Fatalf("query %v", r.URL.Query())
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"clients": []any{map[string]any{"id": 7, "full_name": "A B"}},
			},
			"pagination": map[string]any{"page": 1, "per_page": 1, "total_count": 3, "total_pages": 3},
			"rate_limit": map[string]any{"limit": 100, "remaining": 99, "reset": 10},
		})
	}))
	defer srv.Close()

	d := &Dispatcher{Client: apiclient.New(srv.URL, "tok")}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "clients", "list", map[string]any{"per_page": "1"})
	if err != nil {
		t.Fatal(err)
	}
	// envelope.data should be {clients: [...]} — not nested data.data.clients
	data, ok := res.Data.(map[string]any)
	if !ok {
		t.Fatalf("%T", res.Data)
	}
	if _, ok := data["clients"]; !ok {
		t.Fatalf("want clients key, got %#v", data)
	}
	if nested, ok := data["data"]; ok {
		t.Fatalf("double-wrapped data: %#v", nested)
	}
	if res.Meta["pagination"] == nil {
		t.Fatalf("meta pagination missing: %#v", res.Meta)
	}
}

func TestDispatchShowMatchesRailsShow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/clients/42" {
			t.Fatalf("path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"client": map[string]any{
					"id": 42, "first_name": "Ann", "last_name": "Lee",
					"medicare_number": nil, "created_at": "2024-01-02T03:04:05Z",
				},
			},
			"rate_limit": map[string]any{"limit": 100, "remaining": 98, "reset": 10},
		})
	}))
	defer srv.Close()

	d := &Dispatcher{Client: apiclient.New(srv.URL, "tok")}
	d.Client.HTTPClient = srv.Client()
	res, err := d.Call(context.Background(), "clients", "show", map[string]any{"id": "42"})
	if err != nil {
		t.Fatal(err)
	}
	data := res.Data.(map[string]any)
	client := data["client"].(map[string]any)
	if client["first_name"] != "Ann" {
		t.Fatalf("%#v", client)
	}
}

func TestDispatchCreateSendsClientWrapperAndAccepts201(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/clients" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		if err := json.Unmarshal(body, &m); err != nil {
			t.Fatal(err)
		}
		client, ok := m["client"].(map[string]any)
		if !ok || client["first_name"] != "Jane" || client["last_name"] != "Doe" {
			t.Fatalf("body %s", body)
		}
		w.Header().Set("Location", "http://example/api/v1/clients/9")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"client": map[string]any{"id": 9, "first_name": "Jane", "last_name": "Doe"}},
		})
	}))
	defer srv.Close()

	d := &Dispatcher{Client: apiclient.New(srv.URL, "tok"), AllowWrites: true}
	d.Client.HTTPClient = srv.Client()
	res, err := d.Call(context.Background(), "clients", "create", map[string]any{
		"first_name": "Jane", "last_name": "Doe",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "client created" {
		t.Fatalf("%+v", res)
	}
}

func TestDispatchArchivePatchPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/v1/clients/5/archive" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"client": map[string]any{"id": 5, "archived_at": "2024-06-01T00:00:00Z"}},
		})
	}))
	defer srv.Close()

	d := &Dispatcher{Client: apiclient.New(srv.URL, "tok"), AllowWrites: true}
	d.Client.HTTPClient = srv.Client()
	res, err := d.Call(context.Background(), "clients", "archive", map[string]any{"id": "5"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Summary, "archived") {
		t.Fatalf("%+v", res)
	}
}

func TestDispatchDestroyRequiresArchiveSemantics(t *testing.T) {
	// Rails: destroy of non-archived → 422 with errors[].message
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("method %s", r.Method)
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errors": []any{map[string]any{
				"field": "base", "message": "Archive this client before deleting",
			}},
		})
	}))
	defer srv.Close()

	d := &Dispatcher{Client: apiclient.New(srv.URL, "tok"), AllowWrites: true}
	d.Client.HTTPClient = srv.Client()
	_, err := d.Call(context.Background(), "clients", "destroy", map[string]any{"id": "1"})
	ce := output.AsCLIError(err)
	if !strings.Contains(ce.Body.Message, "Archive this client before deleting") {
		t.Fatalf("%v", err)
	}
}

func TestDispatchDestroyNoContent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/api/v1/clients/9" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	d := &Dispatcher{Client: apiclient.New(srv.URL, "tok"), AllowWrites: true}
	d.Client.HTTPClient = srv.Client()
	res, err := d.Call(context.Background(), "clients", "destroy", map[string]any{"id": "9"})
	if err != nil {
		t.Fatal(err)
	}
	data := res.Data.(map[string]any)
	if data["deleted"] != true || data["id"] != "9" {
		t.Fatalf("%#v", data)
	}
}

func TestDispatchMergeSuccessTopLevelBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/clients/10/merge" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var m map[string]any
		_ = json.Unmarshal(body, &m)
		if m["loser_id"] != "11" || m["merge_reason"] != "dup" {
			t.Fatalf("body %s", body)
		}
		// Success shape is top-level (no data wrapper) per controller#merge
		_ = json.NewEncoder(w).Encode(map[string]any{
			"merged": true, "winner_id": 10, "loser_id": 11,
			"moved_record_counts": map[string]any{},
			"rate_limit":          map[string]any{"limit": 100, "remaining": 1, "reset": 5},
		})
	}))
	defer srv.Close()

	d := &Dispatcher{Client: apiclient.New(srv.URL, "tok"), AllowWrites: true}
	d.Client.HTTPClient = srv.Client()
	res, err := d.Call(context.Background(), "clients", "merge", map[string]any{
		"id": "10", "loser_id": "11", "merge_reason": "dup",
	})
	if err != nil {
		t.Fatal(err)
	}
	data := res.Data.(map[string]any)
	if data["merged"] != true {
		t.Fatalf("%#v", data)
	}
	if _, ok := data["rate_limit"]; ok {
		t.Fatalf("rate_limit should be meta only, got data %#v", data)
	}
	if res.Meta["rate_limit"] == nil {
		t.Fatalf("meta %#v", res.Meta)
	}
}

func TestDispatchMergeSingularError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "Cannot merge a client into itself"})
	}))
	defer srv.Close()

	d := &Dispatcher{Client: apiclient.New(srv.URL, "tok"), AllowWrites: true}
	d.Client.HTTPClient = srv.Client()
	_, err := d.Call(context.Background(), "clients", "merge", map[string]any{"id": "1", "loser_id": "1"})
	ce := output.AsCLIError(err)
	if ce.Body.Message != "Cannot merge a client into itself" {
		t.Fatalf("%v", err)
	}
}

func TestCatalogClientsIncludesDestroy(t *testing.T) {
	d, ok := ByKey("clients")
	if !ok {
		t.Fatal("no clients")
	}
	a, ok := FindAction(d, "destroy")
	if !ok || !a.Implemented || a.Method != "DELETE" || !a.Destructive {
		t.Fatalf("%+v ok=%v", a, ok)
	}
}

// Sources: ReceptionStar docs/_api/20_significant_dates/significant-dates.md
//
//	app/controllers/clients/significant_dates_controller.rb
//	config/routes/tenanted_api_routes.rb (nested under clients)
func TestDispatchSignificantDatesMatchRailsNestedPaths(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method %s", r.Method)
		}
		switch r.URL.Path {
		case "/api/v1/clients/01JCLIENT/significant_dates":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"significant_dates": []any{
						map[string]any{
							"id": "01JSDATE", "label": "Fee review", "occurs_on": "2026-07-01",
							"status": "upcoming", "client_id": "01JCLIENT",
						},
					},
				},
				"rate_limit": map[string]any{"limit": 120, "remaining": 118, "reset": 60},
			})
		case "/api/v1/clients/01JCLIENT/significant_dates/01JSDATE":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"significant_date": map[string]any{
						"id": "01JSDATE", "label": "Fee review", "occurs_on": "2026-07-01",
						"flag_on": "2026-06-03", "remind_days_before": 28,
						"status": "upcoming", "client_id": "01JCLIENT",
					},
				},
				"rate_limit": map[string]any{"limit": 120, "remaining": 117, "reset": 60},
			})
		default:
			t.Fatalf("path %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	d := &Dispatcher{Client: apiclient.New(srv.URL, "tok")}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "clients", "list_significant_dates", map[string]any{
		"client_id": "01JCLIENT",
	})
	if err != nil {
		t.Fatal(err)
	}
	data := res.Data.(map[string]any)
	if _, ok := data["significant_dates"]; !ok {
		t.Fatalf("want significant_dates key, got %#v", data)
	}
	if nested, ok := data["data"]; ok {
		t.Fatalf("double-wrapped data: %#v", nested)
	}

	res, err = d.Call(context.Background(), "clients", "show_significant_date", map[string]any{
		"client_id": "01JCLIENT",
		"id":        "01JSDATE",
	})
	if err != nil {
		t.Fatal(err)
	}
	sd := res.Data.(map[string]any)["significant_date"].(map[string]any)
	if sd["id"] != "01JSDATE" || sd["remind_days_before"] != float64(28) {
		t.Fatalf("%#v", sd)
	}
}

// Sources: ReceptionStar docs/_api/21_session_counters/session-counters.md
//
//	app/controllers/clients/session_counters_controller.rb
//	config/routes/tenanted_api_routes.rb (nested under clients)
func TestDispatchSessionCountersMatchRails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/clients/01JCLI/session_counters":
			if r.URL.RawQuery != "" {
				t.Errorf("unexpected query %q", r.URL.RawQuery)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"session_counters": []any{
						map[string]any{
							"id": "01JSC1", "label": "Better Access 2026", "unit": "sessions",
							"allocated": "10.0", "used": "3.0", "remaining": "7.0",
							"remaining_summary": "7 of 10 sessions left", "status": "ok",
							"client_id": "01JCLI",
						},
					},
				},
				"rate_limit": map[string]any{"limit": 120, "remaining": 119, "reset": 60},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/clients/01JCLI/session_counters/01JSC1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"session_counter": map[string]any{
						"id": "01JSC1", "label": "Better Access 2026", "client_id": "01JCLI",
						"recent_draws": []any{
							map[string]any{"engagement_id": "01JE1", "quantity": "1.0", "quantity_summary": "1 session"},
						},
					},
				},
				"rate_limit": map[string]any{"limit": 120, "remaining": 118, "reset": 60},
			})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	d := &Dispatcher{Client: apiclient.New(srv.URL, "tok")}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "clients", "list_session_counters", map[string]any{
		"client_id": "01JCLI",
	})
	if err != nil {
		t.Fatal(err)
	}
	data := res.Data.(map[string]any)
	list, ok := data["session_counters"].([]any)
	if !ok || len(list) != 1 {
		t.Fatalf("list data %#v", data)
	}
	row := list[0].(map[string]any)
	if row["id"] != "01JSC1" || row["remaining_summary"] != "7 of 10 sessions left" {
		t.Fatalf("row %#v", row)
	}
	if _, hasDraws := row["recent_draws"]; hasDraws {
		t.Fatal("list payload should not include recent_draws")
	}

	res, err = d.Call(context.Background(), "clients", "show_session_counter", map[string]any{
		"client_id": "01JCLI", "id": "01JSC1",
	})
	if err != nil {
		t.Fatal(err)
	}
	sc := res.Data.(map[string]any)["session_counter"].(map[string]any)
	if sc["id"] != "01JSC1" {
		t.Fatalf("%#v", sc)
	}
	draws, ok := sc["recent_draws"].([]any)
	if !ok || len(draws) != 1 {
		t.Fatalf("recent_draws %#v", sc["recent_draws"])
	}
}

// Sources: ReceptionStar app/controllers/clients/callouts_controller.rb
//
//	app/views/clients/callouts/index.json.jb, show.json.jb, _callout.json.jb
//	config/routes/tenanted_api_routes.rb (nested under clients)
func TestDispatchCalloutsMatchRailsNestedPaths(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method %s", r.Method)
		}
		switch r.URL.Path {
		case "/api/v1/clients/01JCLIENT/callouts":
			if r.URL.RawQuery != "" {
				t.Errorf("unexpected query %q", r.URL.RawQuery)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"callouts": []any{
						map[string]any{
							"id": "01JCO1", "content": "Allergic to latex", "position": 0,
							"client_id": "01JCLIENT", "created_by_user_id": "01JU1",
							"created_at": "2026-01-15T10:00:00Z", "updated_at": "2026-01-15T10:00:00Z",
						},
					},
				},
				"rate_limit": map[string]any{"limit": 120, "remaining": 118, "reset": 60},
			})
		case "/api/v1/clients/01JCLIENT/callouts/01JCO1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"callout": map[string]any{
						"id": "01JCO1", "content": "Allergic to latex", "position": 0,
						"client_id": "01JCLIENT", "created_by_user_id": "01JU1",
						"created_at": "2026-01-15T10:00:00Z", "updated_at": "2026-01-15T10:00:00Z",
					},
				},
				"rate_limit": map[string]any{"limit": 120, "remaining": 117, "reset": 60},
			})
		default:
			t.Fatalf("path %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	d := &Dispatcher{Client: apiclient.New(srv.URL, "tok")}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "clients", "list_callouts", map[string]any{
		"client_id": "01JCLIENT",
	})
	if err != nil {
		t.Fatal(err)
	}
	data := res.Data.(map[string]any)
	list, ok := data["callouts"].([]any)
	if !ok || len(list) != 1 {
		t.Fatalf("want callouts key, got %#v", data)
	}
	if nested, ok := data["data"]; ok {
		t.Fatalf("double-wrapped data: %#v", nested)
	}
	row := list[0].(map[string]any)
	if row["id"] != "01JCO1" || row["content"] != "Allergic to latex" || row["position"] != float64(0) {
		t.Fatalf("row %#v", row)
	}

	res, err = d.Call(context.Background(), "clients", "show_callout", map[string]any{
		"client_id": "01JCLIENT",
		"id":        "01JCO1",
	})
	if err != nil {
		t.Fatal(err)
	}
	co := res.Data.(map[string]any)["callout"].(map[string]any)
	if co["id"] != "01JCO1" || co["created_by_user_id"] != "01JU1" {
		t.Fatalf("%#v", co)
	}
}
