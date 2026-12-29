package audit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

const (
	maxPageBytes = 2 << 20
	pageTimeout  = 10 * time.Second
)

// CheckURL fetches one unauthenticated page. Redirects require an explicit new target.
func CheckURL(ctx context.Context, target string) (Report, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil || req.URL.Hostname() == "" || (req.URL.Scheme != "http" && req.URL.Scheme != "https") {
		return Report{}, errors.New("expected an absolute HTTP or HTTPS URL with a host")
	}
	if req.URL.User != nil {
		return Report{}, errors.New("use a URL without embedded credentials")
	}
	req.Header.Set("Accept", "text/html")
	req.Header.Set("User-Agent", "a11y-sift")
	client := http.Client{
		Timeout: pageTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		// Avoid echoing query strings, which may contain tokens.
		var requestErr *url.Error
		if errors.As(err, &requestErr) {
			err = requestErr.Err
		}
		return Report{}, fmt.Errorf("fetch page: %w", err)
	}
	defer resp.Body.Close()
	reader, err := readHTML(resp)
	if err != nil {
		return Report{}, err
	}
	return Inspect(reader)
}

func readHTML(resp *http.Response) (io.Reader, error) {
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return nil, fmt.Errorf("HTTP %d: redirects are disabled, supply the final URL", resp.StatusCode)
	}
	if resp.StatusCode == http.StatusPartialContent {
		return nil, errors.New("HTTP 206: cannot audit a partial page")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("fetch page: HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}
	contentType := resp.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "text/html" {
		return nil, errors.New("expected a text/html response")
	}
	if enc := resp.Header.Get("Content-Encoding"); enc != "" && !strings.EqualFold(enc, "identity") {
		return nil, errors.New("unsupported content encoding")
	}

	// Read one extra byte to distinguish an exact fit from a truncated page.
	page, err := io.ReadAll(io.LimitReader(resp.Body, maxPageBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read page: %w", err)
	}
	if len(page) > maxPageBytes {
		return nil, errors.New("HTML exceeds the 2 MiB limit")
	}
	if len(bytes.TrimSpace(page)) == 0 {
		return nil, errors.New("empty HTML response")
	}
	reader, err := charset.NewReader(bytes.NewReader(page), contentType)
	if err != nil {
		return nil, fmt.Errorf("decode HTML: %w", err)
	}
	return reader, nil
}
