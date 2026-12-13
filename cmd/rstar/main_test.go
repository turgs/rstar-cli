package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBinarySmoke(t *testing.T) {
	bin := buildTestBinary(t)

	out, err := exec.Command(bin, "version").CombinedOutput()
	if err != nil {
		t.Fatalf("version: %v %s", err, out)
	}
	if !strings.Contains(string(out), "rstar ") {
		t.Fatalf("version output: %s", out)
	}

	out, err = exec.Command(bin, "help").CombinedOutput()
	if err != nil {
		t.Fatalf("help: %v %s", err, out)
	}
	if !strings.Contains(string(out), "ReceptionStar") {
		t.Fatalf("help: %s", out)
	}

	out, err = exec.Command(bin, "help", "--agent").CombinedOutput()
	if err != nil {
		t.Fatalf("help --agent: %v %s", err, out)
	}
	if !strings.Contains(string(out), "Envelope") {
		t.Fatalf("agent help: %s", out)
	}

	// Ticket acceptance: --help --agent (persistent flag + HelpFunc), not only help --agent.
	out, err = exec.Command(bin, "--help", "--agent").CombinedOutput()
	if err != nil {
		t.Fatalf("--help --agent: %v %s", err, out)
	}
	if !strings.Contains(string(out), "Envelope") || !strings.Contains(string(out), "PHI") {
		t.Fatalf("--help --agent: %s", out)
	}

	out, err = exec.Command(bin, "commands", "--json").CombinedOutput()
	if err != nil {
		t.Fatalf("commands: %v %s", err, out)
	}
	if !strings.Contains(string(out), `"ok": true`) {
		t.Fatalf("commands json: %s", out)
	}

	dir := t.TempDir()
	cmd := exec.Command(bin, "doctor", "--json")
	cmd.Env = append(os.Environ(), "RSTAR_CONFIG_DIR="+dir, "RSTAR_BASE_URL=", "RSTAR_TOKEN=", "RSTAR_PROFILE=")
	out, err = cmd.CombinedOutput()
	// doctor fails without auth — exit non-zero is expected
	if !strings.Contains(string(out), "checks") {
		t.Fatalf("doctor: err=%v out=%s", err, out)
	}

	out, err = exec.Command(bin, "skill", "show").CombinedOutput()
	if err != nil {
		t.Fatalf("skill show: %v %s", err, out)
	}
	if !strings.Contains(string(out), "Agent invariants") {
		t.Fatalf("skill: %s", out)
	}
}

func TestSettingsListFlags(t *testing.T) {
	bin := buildTestBinary(t)
	for _, resource := range []string{"locations", "practitioners"} {
		t.Run(resource, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if r.Method != http.MethodGet || r.URL.Path != "/api/v1/"+resource ||
					q.Get("fields") != "id" || q.Get("per_page") != "0" || q.Has("page") {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				_, _ = w.Write([]byte(`{"data":{"` + resource + `":[{"id":"test-id"}]}}`))
			}))
			defer srv.Close()

			cmd := exec.Command(bin, "settings", resource, "--fields", "id", "--per-page", "0", "--json")
			cmd.Env = append(os.Environ(), "RSTAR_CONFIG_DIR="+t.TempDir(), "RSTAR_BASE_URL="+srv.URL, "RSTAR_TOKEN=test-token", "RSTAR_PROFILE=")
			out, err := cmd.CombinedOutput()
			if err != nil || !strings.Contains(string(out), `"id": "test-id"`) {
				t.Fatalf("settings %s: err=%v out=%s", resource, err, out)
			}
		})
	}
}

func buildTestBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "rstar")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join() // this package
	// run from module root
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command("go", "build", "-o", bin, "./cmd/rstar")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	return bin
}
