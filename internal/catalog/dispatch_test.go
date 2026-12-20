package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/turgs/rstar-cli/internal/apiclient"
	"github.com/turgs/rstar-cli/internal/output"
)

func TestDispatchDescribeAndWhoami(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/heart/authed" {
			t.Fatalf("path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"heart": "x", "user": "a@b.co"},
		})
	}))
	defer srv.Close()

	d := &Dispatcher{
		Client:      apiclient.New(srv.URL, "tok"),
		Profile:     ProfileInfo{ProfileName: "acme", BaseURL: srv.URL},
		AllowWrites: false,
	}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "identity", "describe", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Data == nil {
		t.Fatal("nil describe")
	}

	res, err = d.Call(context.Background(), "identity", "whoami", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "authenticated" {
		t.Fatalf("%+v", res)
	}
}

func TestWriteDenied(t *testing.T) {
	d := &Dispatcher{Client: apiclient.New("http://example", "t"), AllowWrites: false}
	_, err := d.Call(context.Background(), "clients", "create", map[string]any{"first_name": "A", "last_name": "B"})
	ce := output.AsCLIError(err)
	if ce.Body.Code != output.CodeWriteDenied {
		t.Fatalf("got %v", err)
	}
}

func TestUnknownDomainFailsClosed(t *testing.T) {
	d := &Dispatcher{}
	_, err := d.Call(context.Background(), "nope", "list", nil)
	if output.AsCLIError(err).Body.Code != output.CodeDomainDenied {
		t.Fatalf("%v", err)
	}
}

func TestClientsList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("search") != "ann" {
			t.Fatalf("query %v", r.URL.Query())
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":       map[string]any{"clients": []any{}},
			"pagination": map[string]any{"page": 1, "per_page": 25, "total_count": 0, "total_pages": 0},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	res, err := d.Call(context.Background(), "clients", "search", map[string]any{"q": "ann"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "clients search" {
		t.Fatalf("%+v", res)
	}
}

func TestNotImplementedRoadmap(t *testing.T) {
	d := &Dispatcher{Client: apiclient.New("http://x", "t"), AllowWrites: false}
	_, err := d.Call(context.Background(), "clinical", "list_case_notes", nil)
	if output.AsCLIError(err).Body.Code != output.CodeNotImpl {
		t.Fatalf("%v", err)
	}
	// Calendar writes stay off this slice.
	_, err = d.Call(context.Background(), "calendar", "create", map[string]any{})
	if output.AsCLIError(err).Body.Code != output.CodeWriteDenied {
		t.Fatalf("expected write denied without --write, got %v", err)
	}
	d.AllowWrites = true
	_, err = d.Call(context.Background(), "calendar", "create", map[string]any{})
	if output.AsCLIError(err).Body.Code != output.CodeNotImpl {
		t.Fatalf("expected not_impl for calendar.create, got %v", err)
	}
}

func TestCalendarListDefaultsIsAppointment(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/engagements" {
			t.Fatalf("path %s", r.URL.Path)
		}
		if r.URL.Query().Get("is_appointment") != "true" {
			t.Fatalf("query %v", r.URL.Query())
		}
		if r.URL.Query().Get("from_date") != "2026-01-01" {
			t.Fatalf("from_date %v", r.URL.Query())
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":       map[string]any{"engagements": []any{}},
			"pagination": map[string]any{"page": 1, "per_page": 25, "total_count": 0, "total_pages": 0},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	res, err := d.Call(context.Background(), "calendar", "list", map[string]any{"from_date": "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "appointments listed" {
		t.Fatalf("%+v", res)
	}
	data := res.Data.(map[string]any)
	if _, ok := data["engagements"]; !ok {
		t.Fatalf("%#v", data)
	}
}

// MCP JSON unmarshals booleans as bool; must not be treated as "unset" (hosted had a blank? bug).
func TestCalendarListBoolFalseIsAppointment(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("is_appointment") != "false" {
			t.Fatalf("query %v", r.URL.Query())
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"engagements": []any{}},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	_, err := d.Call(context.Background(), "calendar", "list", map[string]any{"is_appointment": false})
	if err != nil {
		t.Fatal(err)
	}
}

// Encoded slash / .. in ids must fail closed in the client (not rewrite to /api/v1/admin).
func TestCalendarShowPathInjectionRejected(t *testing.T) {
	d := &Dispatcher{Client: apiclient.New("https://example.com", "t")}
	for _, id := range []string{"../admin", "..%2Fadmin", "a/b", "a%2Fb", `..\admin`} {
		_, err := d.Call(context.Background(), "calendar", "show", map[string]any{"id": id})
		if err == nil {
			t.Fatalf("expected reject for id %q", id)
		}
		ce := output.AsCLIError(err)
		if ce.Body.Code != output.CodeUsage {
			t.Fatalf("id %q: want usage, got %v", id, err)
		}
		if !strings.Contains(ce.Body.Message, "invalid path") {
			t.Fatalf("id %q: message %q", id, ce.Body.Message)
		}
	}
}

func TestBillingShowPathInjectionRejected(t *testing.T) {
	d := &Dispatcher{Client: apiclient.New("https://example.com", "t")}
	for _, action := range []string{"show_invoice", "show_payment", "show_credit"} {
		_, err := d.Call(context.Background(), "billing", action, map[string]any{"id": "a/b"})
		if err == nil {
			t.Fatalf("%s: expected reject", action)
		}
		if output.AsCLIError(err).Body.Code != output.CodeUsage {
			t.Fatalf("%s: got %v", action, err)
		}
	}
}

func TestSessionCounterPathInjectionRejected(t *testing.T) {
	d := &Dispatcher{Client: apiclient.New("https://example.com", "t")}
	for _, id := range []string{"a/b", "../admin", "a%2Fb"} {
		_, err := d.Call(context.Background(), "clients", "list_session_counters", map[string]any{"client_id": id})
		if err == nil {
			t.Fatalf("list client_id %q: expected reject", id)
		}
		if output.AsCLIError(err).Body.Code != output.CodeUsage {
			t.Fatalf("list client_id %q: got %v", id, err)
		}
		_, err = d.Call(context.Background(), "clients", "show_session_counter", map[string]any{
			"client_id": "ok", "id": id,
		})
		if err == nil {
			t.Fatalf("show id %q: expected reject", id)
		}
		if output.AsCLIError(err).Body.Code != output.CodeUsage {
			t.Fatalf("show id %q: got %v", id, err)
		}
	}
}

func TestClientsListAndShowSessionCounters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/clients/cli1/session_counters" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"session_counters": []any{
						map[string]any{"id": "sc1", "label": "Better Access 2026", "remaining": "7.0"},
					},
				},
				"rate_limit": map[string]any{"limit": 120, "remaining": 119, "reset": 60},
			})
		case r.URL.Path == "/api/v1/clients/cli1/session_counters/sc1" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"session_counter": map[string]any{
						"id": "sc1", "label": "Better Access 2026",
						"recent_draws": []any{map[string]any{"engagement_id": "e1", "quantity": "1.0"}},
					},
				},
			})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "clients", "list_session_counters", map[string]any{"client_id": "cli1"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "session counters listed" {
		t.Fatalf("%+v", res)
	}
	data := res.Data.(map[string]any)
	if _, ok := data["session_counters"]; !ok {
		t.Fatalf("want session_counters key, got %#v", data)
	}
	if res.Meta["rate_limit"] == nil {
		t.Fatalf("meta rate_limit missing: %#v", res.Meta)
	}

	res, err = d.Call(context.Background(), "clients", "show_session_counter", map[string]any{
		"client_id": "cli1", "id": "sc1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "session counter sc1" {
		t.Fatalf("%+v", res)
	}
	sc := res.Data.(map[string]any)["session_counter"].(map[string]any)
	if sc["id"] != "sc1" {
		t.Fatalf("%#v", sc)
	}
	if _, ok := sc["recent_draws"]; !ok {
		t.Fatalf("show should include recent_draws: %#v", sc)
	}
}

func TestClientsSessionCountersRequireClientID(t *testing.T) {
	d := &Dispatcher{Client: apiclient.New("https://example.com", "t")}
	_, err := d.Call(context.Background(), "clients", "list_session_counters", nil)
	if output.AsCLIError(err).Body.Code != output.CodeUsage {
		t.Fatalf("list: %v", err)
	}
	_, err = d.Call(context.Background(), "clients", "show_session_counter", map[string]any{"id": "sc1"})
	if output.AsCLIError(err).Body.Code != output.CodeUsage {
		t.Fatalf("show missing client_id: %v", err)
	}
	_, err = d.Call(context.Background(), "clients", "show_session_counter", map[string]any{"client_id": "cli1"})
	if output.AsCLIError(err).Body.Code != output.CodeUsage {
		t.Fatalf("show missing id: %v", err)
	}
}

func TestCalloutPathInjectionRejected(t *testing.T) {
	d := &Dispatcher{Client: apiclient.New("https://example.com", "t")}
	for _, id := range []string{"a/b", "../admin", "a%2Fb"} {
		_, err := d.Call(context.Background(), "clients", "list_callouts", map[string]any{"client_id": id})
		if err == nil {
			t.Fatalf("list client_id %q: expected reject", id)
		}
		if output.AsCLIError(err).Body.Code != output.CodeUsage {
			t.Fatalf("list client_id %q: got %v", id, err)
		}
		_, err = d.Call(context.Background(), "clients", "show_callout", map[string]any{
			"client_id": "ok", "id": id,
		})
		if err == nil {
			t.Fatalf("show id %q: expected reject", id)
		}
		if output.AsCLIError(err).Body.Code != output.CodeUsage {
			t.Fatalf("show id %q: got %v", id, err)
		}
	}
}

func TestClientsListAndShowCallouts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/clients/cli1/callouts" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"callouts": []any{
						map[string]any{"id": "co1", "content": "Prefers AM", "position": 0},
					},
				},
				"rate_limit": map[string]any{"limit": 120, "remaining": 119, "reset": 60},
			})
		case r.URL.Path == "/api/v1/clients/cli1/callouts/co1" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"callout": map[string]any{
						"id": "co1", "content": "Prefers AM", "position": 0,
						"client_id": "cli1", "created_by_user_id": "u1",
					},
				},
			})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "clients", "list_callouts", map[string]any{"client_id": "cli1"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "callouts listed" {
		t.Fatalf("%+v", res)
	}
	data := res.Data.(map[string]any)
	if _, ok := data["callouts"]; !ok {
		t.Fatalf("want callouts key, got %#v", data)
	}
	if res.Meta["rate_limit"] == nil {
		t.Fatalf("meta rate_limit missing: %#v", res.Meta)
	}

	res, err = d.Call(context.Background(), "clients", "show_callout", map[string]any{
		"client_id": "cli1", "id": "co1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "callout co1" {
		t.Fatalf("%+v", res)
	}
	co := res.Data.(map[string]any)["callout"].(map[string]any)
	if co["id"] != "co1" || co["content"] != "Prefers AM" {
		t.Fatalf("%#v", co)
	}
}

func TestClientsCalloutsRequireClientID(t *testing.T) {
	d := &Dispatcher{Client: apiclient.New("https://example.com", "t")}
	_, err := d.Call(context.Background(), "clients", "list_callouts", nil)
	if output.AsCLIError(err).Body.Code != output.CodeUsage {
		t.Fatalf("list: %v", err)
	}
	_, err = d.Call(context.Background(), "clients", "show_callout", map[string]any{"id": "co1"})
	if output.AsCLIError(err).Body.Code != output.CodeUsage {
		t.Fatalf("show missing client_id: %v", err)
	}
	_, err = d.Call(context.Background(), "clients", "show_callout", map[string]any{"client_id": "cli1"})
	if output.AsCLIError(err).Body.Code != output.CodeUsage {
		t.Fatalf("show missing id: %v", err)
	}
}

func TestCalendarListRejectsUnknownQueryPollution(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		for _, evil := range []string{"host", "url", "authorization", "path", "method"} {
			if q.Get(evil) != "" {
				t.Fatalf("smuggled %s=%q full=%v", evil, q.Get(evil), q)
			}
		}
		if q.Get("is_appointment") != "true" {
			t.Fatalf("default missing: %v", q)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"engagements": []any{}}})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	_, err := d.Call(context.Background(), "calendar", "list", map[string]any{
		"host": "evil.example", "url": "http://169.254.169.254/", "authorization": "Bearer x",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCalendarShow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/engagements/eng1" {
			t.Fatalf("path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"engagement": map[string]any{"id": "eng1", "is_appointment": true}},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	res, err := d.Call(context.Background(), "calendar", "show", map[string]any{"id": "eng1"})
	if err != nil {
		t.Fatal(err)
	}
	eng := res.Data.(map[string]any)["engagement"].(map[string]any)
	if eng["id"] != "eng1" {
		t.Fatalf("%#v", eng)
	}
}

func TestCalendarListAppointmentTypes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/appointment_types" {
			t.Fatalf("path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"appointment_types": []any{map[string]any{"id": "t1", "name": "Initial"}}},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	res, err := d.Call(context.Background(), "calendar", "list_appointment_types", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "appointment types listed" {
		t.Fatalf("%+v", res)
	}
}

func TestBillingListAndShowInvoice(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/invoices" && r.Method == http.MethodGet:
			if r.URL.Query().Get("client_id") != "c1" {
				t.Fatalf("query %v", r.URL.Query())
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data":       map[string]any{"invoices": []any{}},
				"pagination": map[string]any{"page": 1, "per_page": 25, "total_count": 0, "total_pages": 0},
			})
		case r.URL.Path == "/api/v1/invoices/inv1":
			if r.URL.Query().Get("view") != "summary" {
				t.Fatalf("query %v", r.URL.Query())
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"invoice": map[string]any{"id": "inv1", "total_amount": 100}},
			})
		case r.URL.Path == "/api/v1/invoices/unbilled_appointments":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"clients": []any{}},
			})
		default:
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "billing", "list_invoices", map[string]any{"client_id": "c1"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "invoices listed" {
		t.Fatalf("%+v", res)
	}

	res, err = d.Call(context.Background(), "billing", "show_invoice", map[string]any{"id": "inv1", "view": "summary"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Data.(map[string]any)["invoice"].(map[string]any)["id"] != "inv1" {
		t.Fatalf("%#v", res.Data)
	}

	res, err = d.Call(context.Background(), "billing", "list_unbilled_appointments", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "unbilled appointments listed" {
		t.Fatalf("%+v", res)
	}
}

func TestBillingListAndShowPaymentsAndCredits(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/payments" && r.Method == http.MethodGet:
			q := r.URL.Query()
			if q.Get("invoice_id") != "inv1" || q.Get("from") != "2026-03-01" || q.Get("to") != "2026-03-31" || q.Get("fields") != "id,amount,date" {
				t.Fatalf("payments query %v", q)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data":       map[string]any{"payments": []any{map[string]any{"id": "pay1", "amount": 150.0}}},
				"pagination": map[string]any{"page": 1, "per_page": 25, "total_count": 1, "total_pages": 1},
			})
		case r.URL.Path == "/api/v1/payments/pay1" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"payment": map[string]any{"id": "pay1", "amount": 150.0}},
			})
		case r.URL.Path == "/api/v1/credits" && r.Method == http.MethodGet:
			q := r.URL.Query()
			if q.Get("client_id") != "c1" || q.Get("status") != "2" || q.Get("fields") != "id,status,total_amount" {
				t.Fatalf("credits query %v", q)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data":       map[string]any{"credits": []any{map[string]any{"id": "crd1", "status": "active"}}},
				"pagination": map[string]any{"page": 1, "per_page": 25, "total_count": 1, "total_pages": 1},
			})
		case r.URL.Path == "/api/v1/credits/crd1" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"credit": map[string]any{"id": "crd1", "status": "active"}},
			})
		default:
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "billing", "list_payments", map[string]any{
		"invoice_id": "inv1",
		"from":       "2026-03-01",
		"to":         "2026-03-31",
		"fields":     "id,amount,date",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "payments listed" {
		t.Fatalf("%+v", res)
	}

	res, err = d.Call(context.Background(), "billing", "show_payment", map[string]any{"id": "pay1"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "payment pay1" || res.Data.(map[string]any)["payment"].(map[string]any)["id"] != "pay1" {
		t.Fatalf("%+v", res)
	}

	res, err = d.Call(context.Background(), "billing", "list_credits", map[string]any{
		"client_id": "c1",
		"status":    "2",
		"fields":    "id,status,total_amount",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "credits listed" {
		t.Fatalf("%+v", res)
	}

	res, err = d.Call(context.Background(), "billing", "show_credit", map[string]any{"id": "crd1"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "credit crd1" || res.Data.(map[string]any)["credit"].(map[string]any)["id"] != "crd1" {
		t.Fatalf("%+v", res)
	}
}

func TestBillingListTaxTypesAndShowTaxCalculation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/tax_types" && r.Method == http.MethodGet:
			q := r.URL.Query()
			if q.Get("page") != "2" || q.Get("per_page") != "50" {
				t.Fatalf("tax_types query %v", q)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"tax_types": []any{
					map[string]any{"id": "tt1", "name": "GST", "percentage": 10.0, "hide_on_invoices": false},
				}},
				"pagination": map[string]any{"page": 2, "per_page": 50, "total_count": 1, "total_pages": 1},
			})
		case r.URL.Path == "/api/v1/tax_calculation" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"tax_calculation": map[string]any{
						"mode":    "inclusive",
						"options": []any{"exclusive", "inclusive", "none"},
					},
				},
			})
		default:
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "billing", "list_tax_types", map[string]any{
		"page": 2, "per_page": 50,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "tax types listed" {
		t.Fatalf("%+v", res)
	}
	types := res.Data.(map[string]any)["tax_types"].([]any)
	if len(types) != 1 || types[0].(map[string]any)["id"] != "tt1" {
		t.Fatalf("%#v", res.Data)
	}

	res, err = d.Call(context.Background(), "billing", "show_tax_calculation", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "tax calculation" {
		t.Fatalf("%+v", res)
	}
	calc := res.Data.(map[string]any)["tax_calculation"].(map[string]any)
	if calc["mode"] != "inclusive" {
		t.Fatalf("%#v", res.Data)
	}
}

func TestSettingsListLocationsAndPractitioners(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/locations" && r.Method == http.MethodGet:
			if r.URL.Query().Get("search") != "main" {
				t.Errorf("query %v", r.URL.Query())
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data":       map[string]any{"locations": []any{map[string]any{"id": "loc1", "name": "Main"}}},
				"pagination": map[string]any{"page": 1, "per_page": 25, "total_count": 1, "total_pages": 1},
			})
		case r.URL.Path == "/api/v1/practitioners" && r.Method == http.MethodGet:
			if r.URL.Query().Get("location_id") != "loc1" {
				t.Errorf("query %v", r.URL.Query())
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data":       map[string]any{"practitioners": []any{map[string]any{"id": "u1", "first_name": "Ann"}}},
				"pagination": map[string]any{"page": 1, "per_page": 25, "total_count": 1, "total_pages": 1},
			})
		default:
			t.Errorf("%s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "settings", "list_locations", map[string]any{"search": "main"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "locations listed" {
		t.Fatalf("%+v", res)
	}
	locs := res.Data.(map[string]any)["locations"].([]any)
	if len(locs) != 1 {
		t.Fatalf("%#v", res.Data)
	}

	res, err = d.Call(context.Background(), "settings", "list_practitioners", map[string]any{"location_id": "loc1"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "practitioners listed" {
		t.Fatalf("%+v", res)
	}
}

func TestReportsListAvailableAndTaxSummary(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/reports/tax_summary" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		gotQuery = r.URL.RawQuery
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"tax_summary": map[string]any{
					"from_date": "2026-01-01",
					"to_date":   "2026-01-31",
					"rows":      []any{map[string]any{"label": "GST", "tax_invoiced": 10.0}},
				},
			},
			"rate_limit": map[string]any{"limit": 120, "remaining": 119},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "reports", "list_available", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "available reports" {
		t.Fatalf("%+v", res)
	}
	reps := res.Data.(map[string]any)["reports"].([]map[string]any)
	if len(reps) != 1 || reps[0]["id"] != "tax_summary" {
		t.Fatalf("%#v", res.Data)
	}

	res, err = d.Call(context.Background(), "reports", "tax_summary", map[string]any{
		"from_date":      "2026-01-01",
		"to_date":        "2026-01-31",
		"include_detail": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "tax summary" {
		t.Fatalf("%+v", res)
	}
	if !strings.Contains(gotQuery, "from_date=2026-01-01") ||
		!strings.Contains(gotQuery, "to_date=2026-01-31") ||
		!strings.Contains(gotQuery, "include_detail=true") {
		t.Fatalf("query %q", gotQuery)
	}
	summary := res.Data.(map[string]any)["tax_summary"].(map[string]any)
	if summary["from_date"] != "2026-01-01" {
		t.Fatalf("%#v", res.Data)
	}
	if res.Meta == nil || res.Meta["rate_limit"] == nil {
		t.Fatalf("meta %#v", res.Meta)
	}
}

func TestReportsTaxSummaryOmitDetailWhenFalse(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"tax_summary": map[string]any{"rows": []any{}}},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	_, err := d.Call(context.Background(), "reports", "tax_summary", map[string]any{
		"include_detail": false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(gotQuery, "include_detail") {
		t.Fatalf("false include_detail must be omitted: %q", gotQuery)
	}
}

func TestClientsSignificantDatesReads(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/clients/cli1/significant_dates" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"significant_dates": []any{
						map[string]any{"id": "sd1", "label": "NDIS plan end", "occurs_on": "2026-12-01"},
					},
				},
				"rate_limit": map[string]any{"limit": 120, "remaining": 119, "reset": 60},
			})
		case r.URL.Path == "/api/v1/clients/cli1/significant_dates/sd1" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"significant_date": map[string]any{
						"id": "sd1", "label": "NDIS plan end", "occurs_on": "2026-12-01", "client_id": "cli1",
					},
				},
			})
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()

	res, err := d.Call(context.Background(), "clients", "list_significant_dates", map[string]any{
		"client_id": "cli1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "significant dates listed" {
		t.Fatalf("%+v", res)
	}
	dates := res.Data.(map[string]any)["significant_dates"].([]any)
	if len(dates) != 1 {
		t.Fatalf("%#v", res.Data)
	}
	if res.Meta == nil || res.Meta["rate_limit"] == nil {
		t.Fatalf("meta %#v", res.Meta)
	}

	res, err = d.Call(context.Background(), "clients", "show_significant_date", map[string]any{
		"client_id": "cli1",
		"id":        "sd1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "significant date sd1" {
		t.Fatalf("%+v", res)
	}
	sd := res.Data.(map[string]any)["significant_date"].(map[string]any)
	if sd["id"] != "sd1" || sd["label"] != "NDIS plan end" {
		t.Fatalf("%#v", sd)
	}
}

func TestClientsSignificantDatesRequireClientID(t *testing.T) {
	d := &Dispatcher{Client: apiclient.New("https://example.com", "t")}
	_, err := d.Call(context.Background(), "clients", "list_significant_dates", nil)
	if output.AsCLIError(err).Body.Code != output.CodeUsage {
		t.Fatalf("list: got %v", err)
	}
	_, err = d.Call(context.Background(), "clients", "show_significant_date", map[string]any{"id": "sd1"})
	if output.AsCLIError(err).Body.Code != output.CodeUsage {
		t.Fatalf("show missing client_id: got %v", err)
	}
	_, err = d.Call(context.Background(), "clients", "show_significant_date", map[string]any{"client_id": "cli1"})
	if output.AsCLIError(err).Body.Code != output.CodeUsage {
		t.Fatalf("show missing id: got %v", err)
	}
}

func TestClientsSignificantDatesPathInjectionRejected(t *testing.T) {
	d := &Dispatcher{Client: apiclient.New("https://example.com", "t")}
	for _, bad := range []string{"../admin", "a/b", "a%2Fb"} {
		_, err := d.Call(context.Background(), "clients", "list_significant_dates", map[string]any{
			"client_id": bad,
		})
		if err == nil || output.AsCLIError(err).Body.Code != output.CodeUsage {
			t.Fatalf("list client_id %q: got %v", bad, err)
		}
		_, err = d.Call(context.Background(), "clients", "show_significant_date", map[string]any{
			"client_id": "cli1",
			"id":        bad,
		})
		if err == nil || output.AsCLIError(err).Body.Code != output.CodeUsage {
			t.Fatalf("show id %q: got %v", bad, err)
		}
	}
}
