package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCLIArguments(t *testing.T) {
	for _, tt := range []struct {
		args []string
		code int
		hint string
	}{
		{nil, 1, "exactly one"},
		{[]string{"--url"}, 1, "needs an argument"},
		{[]string{"--url="}, 1, "HTTP or HTTPS"},
		{[]string{"--url", "bad"}, 1, "HTTP or HTTPS"},
		{[]string{"--url", "file:///local.html"}, 1, "HTTP or HTTPS"},
		{[]string{"--url", "http://user:secret@localhost"}, 1, "credentials"},
		{[]string{"--url", "a", "--url", "b"}, 1, "exactly one"},
		{[]string{"--url", "a", "b"}, 1, "positional"},
		{[]string{"--bad"}, 1, "not defined"},
		{[]string{"--help"}, 0, "Usage:"},
	} {
		var out, diagnostics bytes.Buffer
		code := run(tt.args, &out, &diagnostics)
		if code != tt.code || out.Len() != 0 || !strings.Contains(diagnostics.String(), tt.hint) ||
			strings.Contains(diagnostics.String(), "secret") {
			t.Errorf("%q: code %d, stdout %q, stderr %q", tt.args, code, out.String(), diagnostics.String())
		}
	}
}

// Compare the public JSON keys independently of the production Report type.
// A renamed field or a null findings array must fail even if Go can decode it.
func TestCLIFixtures(t *testing.T) {
	files := http.FileServer(http.Dir(filepath.Join("..", "tests", "fixtures")))
	cases := []struct {
		file     string
		findings string
		wantErr  string
	}{
		{file: "catalog.html", findings: `[]`},
		{file: "missing-fields.html", findings: `[
			{"rule":"page-title","location":"head","evidence":"missing title"},
			{"rule":"html-lang","location":"html","evidence":"missing lang"},
			{"rule":"img-alt","location":"img#hero","evidence":"missing alt"},
			{"rule":"img-alt","location":"img[2]","evidence":"missing alt"},
			{"rule":"image-input-alt","location":"input#buy","evidence":"missing alt"}
		]`},
		{file: "blank-values.html", findings: `[
			{"rule":"page-title","location":"head","evidence":"blank title"},
			{"rule":"html-lang","location":"html","evidence":"blank lang"},
			{"rule":"image-input-alt","location":"input[2]","evidence":"blank alt"}
		]`},
		{file: "inert-markup.html", findings: `[
			{"rule":"img-alt","location":"img[2]","evidence":"missing alt"}
		]`},
		{file: "report.json", wantErr: "expected a text/html response"},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Method != http.MethodGet || r.URL.Path != "/"+tc.file {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				files.ServeHTTP(w, r)
			}))
			defer server.Close()

			var out, diagnostics bytes.Buffer
			code := run([]string{"--url", server.URL + "/" + tc.file}, &out, &diagnostics)
			if got := requests.Load(); got != 1 {
				t.Fatalf("got %d requests, want one GET", got)
			}
			if tc.wantErr != "" {
				if code != 1 || out.Len() != 0 || !strings.Contains(diagnostics.String(), tc.wantErr) {
					t.Fatalf("code %d, stdout %q, stderr %q", code, out.String(), diagnostics.String())
				}
				return
			}
			if code != 0 || diagnostics.Len() != 0 {
				t.Fatalf("code %d, stderr %q", code, diagnostics.String())
			}

			wantJSON := `{"scope":"initial-html","checksRun":4,"findings":` + tc.findings + `}`
			var got, want any
			if err := json.Unmarshal([]byte(wantJSON), &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatalf("expected one JSON report: %v\n%s", err, &out)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %s\nwant %s", &out, wantJSON)
			}
		})
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestCLIWriteFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, "<html lang=en><title>Shop</title>")
	}))
	defer server.Close()
	var diagnostics bytes.Buffer
	if run([]string{"--url", server.URL}, brokenWriter{}, &diagnostics) != 1 ||
		!strings.Contains(diagnostics.String(), "write JSON") {
		t.Fatalf("unexpected diagnostics: %s", &diagnostics)
	}
}
