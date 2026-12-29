package audit

import (
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"time"
)

func TestReadHTMLCharset(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"text/html; charset=windows-1252"}},
		Body:       io.NopCloser(strings.NewReader("<title>Caf\xe9</title>")),
	}
	reader, err := readHTML(resp)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	if err != nil || string(data) != "<title>Café</title>" {
		t.Fatalf("expected UTF-8 HTML, got %q, error %v", data, err)
	}
}

func TestReadHTMLRejectsIncompleteBody(t *testing.T) {
	truncated := io.MultiReader(strings.NewReader("<title>Shop</title>"), iotest.ErrReader(io.ErrUnexpectedEOF))
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"text/html"}},
		Body:       io.NopCloser(truncated),
	}
	if r, err := readHTML(resp); r != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected read failure with no partial document, got %v, %v", r, err)
	}
}

func TestCheckURLLimitAfterDecompression(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Content-Encoding", "gzip")
		body := gzip.NewWriter(w)
		if _, err := io.WriteString(body, strings.Repeat("x", maxPageBytes+1)); err != nil {
			t.Error(err)
		}
		if err := body.Close(); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	report, err := CheckURL(t.Context(), server.URL)
	if err == nil || !strings.Contains(err.Error(), "2 MiB") || report.ChecksRun != 0 {
		t.Fatalf("expected size rejection after decompression, got %+v, %v", report, err)
	}
}

func TestCheckURLRejectsInvalidTargets(t *testing.T) {
	for _, target := range []string{"", "/page", "localhost:3000", "https://", "http://:80",
		"ftp://localhost", "file:///index.html", "http://user:secret@localhost", "http://%"} {
		_, err := CheckURL(t.Context(), target)
		if err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("expected a safe input error for %q, got %v", target, err)
		}
	}
}

func TestCheckURLResponses(t *testing.T) {
	page := `<html lang="en"><title>Test</title>`
	tests := []struct {
		name        string
		status      int
		contentType string
		body        string
		wantErr     string
	}{
		{"html", 200, "text/html; charset=utf-8", page, ""},
		{"missing", 404, "text/html", page, "HTTP 404"},
		{"partial", 206, "text/html", page, "partial"},
		{"json", 200, "application/json", "{}", "text/html"},
		{"empty", 200, "text/html", "  \n", "empty"},
		{"at limit", 200, "text/html", page + strings.Repeat(" ", maxPageBytes-len(page)), ""},
		{"too large", 200, "text/html", strings.Repeat("x", maxPageBytes+1), "2 MiB"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.RequestURI() != "/shop?view=cart" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				w.Header().Set("Content-Type", tt.contentType)
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			}))
			defer server.Close()
			report, err := CheckURL(t.Context(), server.URL+"/shop?view=cart#section")
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) || report.ChecksRun != 0 {
					t.Fatalf("wanted failure containing %q, got %+v, %v", tt.wantErr, report, err)
				}
				return
			}
			if err != nil || report.ChecksRun != 4 || len(report.Findings) != 0 {
				t.Fatalf("unexpected report %+v, error %v", report, err)
			}
		})
	}
}

func TestCheckURLDoesNotFollowRedirects(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.Redirect(w, r, "/next", http.StatusFound)
	}))
	defer server.Close()
	_, err := CheckURL(t.Context(), server.URL)
	if err == nil || !strings.Contains(err.Error(), "final URL") || calls.Load() != 1 {
		t.Fatalf("got %d requests, error %v", calls.Load(), err)
	}
}

func TestCheckURLDeadline(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	_, err := CheckURL(ctx, server.URL+"/?token=secret")
	if !errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "secret") {
		t.Fatalf("expected deadline error without query string, got %v", err)
	}
}
