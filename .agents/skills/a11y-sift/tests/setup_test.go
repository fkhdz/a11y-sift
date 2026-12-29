package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"a11y-sift/internal/audit"
)

// Exercise the exact SKILL.md command outside the repository.
func TestStandaloneCLI(t *testing.T) {
	root := t.TempDir()
	skill := filepath.Join(root, "installed skills", "a11y-sift")
	if err := os.CopyFS(skill, os.DirFS("..")); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.FileServer(http.Dir("testdata")))
	defer server.Close()
	for _, tt := range []struct {
		file string
		want []audit.Finding
	}{
		{"checkout-before.html", []audit.Finding{
			{Rule: "image-input-alt", Location: "input#pay", Evidence: "missing alt"},
		}},
		{"checkout-after.html", []audit.Finding{}},
		{"missing.html", nil},
	} {
		t.Run(tt.file, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), "go", "-C", skill, "run", "-mod=readonly",
				"./scripts", "--url", server.URL+"/"+tt.file)
			cmd.Dir = root
			cmd.Env = append(os.Environ(), "GOWORK=off")
			var diagnostics bytes.Buffer
			cmd.Stderr = &diagnostics
			out, err := cmd.Output()
			if tt.want == nil {
				if err == nil || len(out) != 0 || !strings.Contains(diagnostics.String(), "HTTP 404") {
					t.Fatalf("expected failure with no report, got %s, %s, %v", out, &diagnostics, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("go run: %v\n%s", err, &diagnostics)
			}
			var report audit.Report
			if err := json.Unmarshal(out, &report); err != nil {
				t.Fatalf("invalid JSON: %v\n%s", err, out)
			}
			if report.Scope != "initial-html" || report.ChecksRun != 4 || !reflect.DeepEqual(report.Findings, tt.want) {
				t.Fatalf("unexpected report: %s", out)
			}
		})
	}
}
