package catalog

import (
	"strings"
	"testing"
)

func TestAllHasIdentityAndClients(t *testing.T) {
	keys := map[string]bool{}
	for _, d := range All() {
		keys[d.Key] = true
		if d.Tool == "" || !strings.HasPrefix(d.Tool, "rstar_") {
			t.Fatalf("bad tool %q on %s", d.Tool, d.Key)
		}
	}
	for _, want := range []string{"identity", "clients", "calendar", "billing", "settings", "reports"} {
		if !keys[want] {
			t.Fatalf("missing domain %s", want)
		}
	}
}

func TestFilterUnknownFailsClosed(t *testing.T) {
	_, err := Filter([]string{"nope"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestFilterReadOnly(t *testing.T) {
	d, _ := ByKey("clients")
	out := FilterReadOnly([]Domain{d})
	if len(out) != 1 {
		t.Fatal(out)
	}
	for _, a := range out[0].Actions {
		if !a.ReadOnly {
			t.Fatalf("write slipped through: %s", a.Name)
		}
	}
}

func TestDescribe(t *testing.T) {
	d, _ := ByKey("identity")
	payload, err := d.DescribePayload("")
	if err != nil {
		t.Fatal(err)
	}
	m := payload.(map[string]any)
	if m["domain"] != "identity" {
		t.Fatalf("%v", m)
	}
	act, err := d.DescribePayload("whoami")
	if err != nil {
		t.Fatal(err)
	}
	a := act.(Action)
	if a.Name != "whoami" || !a.Implemented {
		t.Fatalf("%+v", a)
	}
}

func TestImplementedClientsActions(t *testing.T) {
	d, _ := ByKey("clients")
	for _, name := range []string{"list", "show", "search", "create"} {
		a, ok := FindAction(d, name)
		if !ok || !a.Implemented {
			t.Fatalf("%s missing or not implemented", name)
		}
	}
}

func TestImplementedClientsSignificantDateReads(t *testing.T) {
	d, _ := ByKey("clients")
	list, ok := FindAction(d, "list_significant_dates")
	if !ok || !list.Implemented || !list.ReadOnly || list.Method != "GET" ||
		list.Path != "/clients/{client_id}/significant_dates" {
		t.Fatalf("list_significant_dates binding: %+v ok=%v", list, ok)
	}
	show, ok := FindAction(d, "show_significant_date")
	if !ok || !show.Implemented || !show.ReadOnly || show.Method != "GET" ||
		show.Path != "/clients/{client_id}/significant_dates/{id}" {
		t.Fatalf("show_significant_date binding: %+v ok=%v", show, ok)
	}
	hasClientID := false
	for _, p := range list.Params {
		if p.Name == "client_id" && p.Required && p.In == "path" {
			hasClientID = true
			break
		}
	}
	if !hasClientID {
		t.Fatal("list_significant_dates needs required path client_id")
	}
}

func TestImplementedClientsSessionCounterReads(t *testing.T) {
	d, _ := ByKey("clients")
	list, ok := FindAction(d, "list_session_counters")
	if !ok || !list.Implemented || !list.ReadOnly || list.Method != "GET" ||
		list.Path != "/clients/{client_id}/session_counters" {
		t.Fatalf("list_session_counters binding: %+v ok=%v", list, ok)
	}
	show, ok := FindAction(d, "show_session_counter")
	if !ok || !show.Implemented || !show.ReadOnly || show.Method != "GET" ||
		show.Path != "/clients/{client_id}/session_counters/{id}" {
		t.Fatalf("show_session_counter binding: %+v ok=%v", show, ok)
	}
	// Writes stay out of this slice (board turgs/rstar-issues#808).
	for _, name := range []string{"create_session_counter", "update_session_counter", "destroy_session_counter"} {
		if _, ok := FindAction(d, name); ok {
			t.Fatalf("%s should not be catalogued yet", name)
		}
	}
}

func TestImplementedClientsCalloutReads(t *testing.T) {
	d, _ := ByKey("clients")
	list, ok := FindAction(d, "list_callouts")
	if !ok || !list.Implemented || !list.ReadOnly || list.Method != "GET" ||
		list.Path != "/clients/{client_id}/callouts" {
		t.Fatalf("list_callouts binding: %+v ok=%v", list, ok)
	}
	show, ok := FindAction(d, "show_callout")
	if !ok || !show.Implemented || !show.ReadOnly || show.Method != "GET" ||
		show.Path != "/clients/{client_id}/callouts/{id}" {
		t.Fatalf("show_callout binding: %+v ok=%v", show, ok)
	}
	hasClientID := false
	for _, p := range list.Params {
		if p.Name == "client_id" && p.Required && p.In == "path" {
			hasClientID = true
			break
		}
	}
	if !hasClientID {
		t.Fatal("list_callouts needs required path client_id")
	}
	// Writes stay off hosted MCP (board turgs/rstar-issues#900).
	for _, name := range []string{"create_callout", "update_callout", "destroy_callout", "update_callout_positions"} {
		if _, ok := FindAction(d, name); ok {
			t.Fatalf("%s should not be catalogued yet", name)
		}
	}
}

func TestImplementedCalendarBillingReads(t *testing.T) {
	cal, _ := ByKey("calendar")
	for _, name := range []string{"list", "show", "list_appointment_types"} {
		a, ok := FindAction(cal, name)
		if !ok || !a.Implemented || a.Method == "" || a.Path == "" {
			t.Fatalf("calendar.%s missing binding: %+v ok=%v", name, a, ok)
		}
	}
	for _, name := range []string{"create", "update", "cancel", "uncancel"} {
		a, ok := FindAction(cal, name)
		if !ok || a.Implemented {
			t.Fatalf("calendar.%s should stay not implemented", name)
		}
	}

	bill, _ := ByKey("billing")
	for _, name := range []string{
		"list_invoices", "show_invoice",
		"list_payments", "show_payment",
		"list_credits", "show_credit",
		"list_tax_types", "show_tax_calculation",
		"list_unbilled_appointments",
	} {
		a, ok := FindAction(bill, name)
		if !ok || !a.Implemented || !a.ReadOnly || a.Method == "" || a.Path == "" {
			t.Fatalf("billing.%s missing readonly binding: %+v ok=%v", name, a, ok)
		}
	}
	taxTypes, _ := FindAction(bill, "list_tax_types")
	if taxTypes.Path != "/tax_types" || taxTypes.Method != "GET" {
		t.Fatalf("list_tax_types path/method: %+v", taxTypes)
	}
	taxCalc, _ := FindAction(bill, "show_tax_calculation")
	if taxCalc.Path != "/tax_calculation" || taxCalc.Method != "GET" {
		t.Fatalf("show_tax_calculation path/method: %+v", taxCalc)
	}
	a, ok := FindAction(bill, "invoice_unbilled_appointments")
	if !ok || a.Implemented || !a.Synthetic {
		t.Fatalf("invoice_unbilled write should stay not implemented synthetic: %+v", a)
	}
	unbilled, _ := FindAction(bill, "list_unbilled_appointments")
	if !unbilled.Synthetic {
		t.Fatal("list_unbilled_appointments must stay synthetic")
	}
}

func TestImplementedSettingsReads(t *testing.T) {
	set, _ := ByKey("settings")
	for _, name := range []string{"list_locations", "list_practitioners"} {
		a, ok := FindAction(set, name)
		if !ok || !a.Implemented || a.Method == "" || a.Path == "" || !a.ReadOnly {
			t.Fatalf("settings.%s missing binding: %+v ok=%v", name, a, ok)
		}
	}
	loc, _ := FindAction(set, "list_locations")
	if loc.Path != "/locations" || loc.Method != "GET" {
		t.Fatalf("list_locations path/method: %+v", loc)
	}
	prac, _ := FindAction(set, "list_practitioners")
	if prac.Path != "/practitioners" || prac.Method != "GET" {
		t.Fatalf("list_practitioners path/method: %+v", prac)
	}
}

func TestImplementedReportsTaxSummary(t *testing.T) {
	rep, ok := ByKey("reports")
	if !ok {
		t.Fatal("missing reports domain")
	}
	list, ok := FindAction(rep, "list_available")
	if !ok || !list.Implemented || !list.ReadOnly || !list.Synthetic {
		t.Fatalf("list_available binding: %+v ok=%v", list, ok)
	}
	tax, ok := FindAction(rep, "tax_summary")
	if !ok || !tax.Implemented || !tax.ReadOnly || tax.Method != "GET" || tax.Path != "/reports/tax_summary" {
		t.Fatalf("tax_summary binding: %+v ok=%v", tax, ok)
	}
	// Former stub "run" is replaced by the dedicated tax_summary action.
	if _, ok := FindAction(rep, "run"); ok {
		t.Fatal("reports.run should not remain after tax_summary vertical")
	}
}
