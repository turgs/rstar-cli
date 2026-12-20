package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/turgs/rstar-cli/internal/apiclient"
)

// Rails contract: EngagementsController#index filters + Invoices unbilled path.
// Sources: ReceptionStar app/controllers/api/v1/engagements_controller.rb
//          app/controllers/api/v1/invoices/unbilled_appointments_controller.rb

func TestRailsEngagementsListFilters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/engagements" {
			t.Fatalf("path %s", r.URL.Path)
		}
		q := r.URL.Query()
		// API accepts only string true/false for is_appointment
		if q.Get("is_appointment") != "true" {
			t.Fatalf("is_appointment %q", q.Get("is_appointment"))
		}
		if q.Get("from_date") != "2026-01-15" {
			t.Fatalf("from_date %q", q.Get("from_date"))
		}
		if q.Get("client_ids") != "c1,c2" {
			t.Fatalf("client_ids %q", q.Get("client_ids"))
		}
		if q.Get("sort") != "start_date:asc" {
			t.Fatalf("sort %q", q.Get("sort"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":       map[string]any{"engagements": []any{}},
			"pagination": map[string]any{"page": 1, "per_page": 25, "total_count": 0, "total_pages": 0},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	_, err := d.Call(context.Background(), "calendar", "list", map[string]any{
		"from":       "2026-01-15", // alias
		"client_ids": "c1,c2",
		"sort":       "start_date:asc",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRailsUnbilledAppointmentsPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/invoices/unbilled_appointments" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"synthetic": true, "clients": []any{}},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	res, err := d.Call(context.Background(), "billing", "list_unbilled_appointments", nil)
	if err != nil {
		t.Fatal(err)
	}
	data := res.Data.(map[string]any)
	if data["synthetic"] != true {
		t.Fatalf("%#v", data)
	}
}

// Rails contract: PaymentsController#index and CreditsController#index filters.
// Sources: ReceptionStar app/controllers/api/v1/payments_controller.rb
//          app/controllers/api/v1/credits_controller.rb

func TestRailsPaymentsListFilters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/payments" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("from") != "2026-03-01" || q.Get("to") != "2026-03-31" {
			t.Fatalf("date range: %v", q)
		}
		if q.Get("invoice_id") != "inv_1" || q.Get("per_page") != "50" {
			t.Fatalf("query: %v", q)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":       map[string]any{"payments": []any{}},
			"pagination": map[string]any{"page": 1, "per_page": 50, "total_count": 0, "total_pages": 0},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	_, err := d.Call(context.Background(), "billing", "list_payments", map[string]any{
		"from":       "2026-03-01",
		"to":         "2026-03-31",
		"invoice_id": "inv_1",
		"per_page":   50,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRailsCreditsListFilters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/credits" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("client_id") != "cli_1" || q.Get("status") != "2" || q.Get("page") != "2" {
			t.Fatalf("query: %v", q)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":       map[string]any{"credits": []any{}},
			"pagination": map[string]any{"page": 2, "per_page": 25, "total_count": 0, "total_pages": 0},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	_, err := d.Call(context.Background(), "billing", "list_credits", map[string]any{
		"client_id": "cli_1",
		"status":    "2",
		"page":      2,
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Rails contract: TaxTypesController#index + TaxCalculationsController#show.
// Sources: ReceptionStar app/controllers/api/v1/tax_types_controller.rb
//          app/controllers/api/v1/tax_calculations_controller.rb
// Docs: docs/_api/14a_tax/tax.md

func TestRailsTaxTypesListPagination(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/tax_types" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("page") != "1" || q.Get("per_page") != "100" {
			t.Fatalf("query: %v", q)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":       map[string]any{"tax_types": []any{}},
			"pagination": map[string]any{"page": 1, "per_page": 100, "total_count": 0, "total_pages": 0},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	_, err := d.Call(context.Background(), "billing", "list_tax_types", map[string]any{
		"page": 1, "per_page": 100,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRailsTaxCalculationShowPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/tax_calculation" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Fatalf("unexpected query %q", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"tax_calculation": map[string]any{
					"mode":    "exclusive",
					"options": []any{"exclusive", "inclusive", "none"},
				},
			},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	res, err := d.Call(context.Background(), "billing", "show_tax_calculation", nil)
	if err != nil {
		t.Fatal(err)
	}
	calc := res.Data.(map[string]any)["tax_calculation"].(map[string]any)
	if calc["mode"] != "exclusive" {
		t.Fatalf("%#v", res.Data)
	}
}

// Rails contract: Api::V1::Reports::TaxSummariesController#show
// Source: ReceptionStar app/controllers/api/v1/reports/tax_summaries_controller.rb
// Docs: docs/_api/22_tax_summary

func TestRailsTaxSummaryQueryParams(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/reports/tax_summary" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("from_date") != "2026-03-01" || q.Get("to_date") != "2026-03-31" {
			t.Fatalf("dates: %v", q)
		}
		if q.Get("include_detail") != "true" {
			t.Fatalf("include_detail: %v", q)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"tax_summary": map[string]any{
					"from_date":    "2026-03-01",
					"to_date":      "2026-03-31",
					"generated_at": "2026-04-01T02:15:00Z",
					"rows":         []any{},
					"detail_lines": []any{},
				},
			},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	res, err := d.Call(context.Background(), "reports", "tax_summary", map[string]any{
		"from_date":      "2026-03-01",
		"to_date":        "2026-03-31",
		"include_detail": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	ts := res.Data.(map[string]any)["tax_summary"].(map[string]any)
	if ts["from_date"] != "2026-03-01" {
		t.Fatalf("%#v", res.Data)
	}
}

// Rails contract: LocationsController#index + PractitionersController#index.
// Sources: ReceptionStar app/controllers/api/v1/locations_controller.rb
//          app/controllers/api/v1/practitioners_controller.rb

func TestRailsLocationsListFilters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/locations" ||
			q.Get("search") != "clinic" || q.Get("page") != "2" ||
			q.Get("per_page") != "10" || q.Get("fields") != "id,name" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":       map[string]any{"locations": []any{}},
			"pagination": map[string]any{"page": 2, "per_page": 10, "total_count": 0, "total_pages": 0},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	_, err := d.Call(context.Background(), "settings", "list_locations", map[string]any{
		"search":   "clinic",
		"page":     2,
		"per_page": 10,
		"fields":   "id,name",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRailsPractitionersListLocationFilter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/practitioners" ||
			q.Get("location_id") != "loc9" || q.Get("fields") != "id,full_name" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"practitioners": []any{}},
		})
	}))
	defer srv.Close()
	d := &Dispatcher{Client: apiclient.New(srv.URL, "t")}
	d.Client.HTTPClient = srv.Client()
	_, err := d.Call(context.Background(), "settings", "list_practitioners", map[string]any{
		"location_id": "loc9",
		"fields":      "id,full_name",
	})
	if err != nil {
		t.Fatal(err)
	}
}
