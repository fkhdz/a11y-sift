package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"a11y-sift/internal/audit"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("a11y-sift", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: a11y-sift --url <http(s)://host/path>")
		fmt.Fprintln(stderr, "Check one page's initial HTML and write a JSON report to stdout.")
	}
	var urls []string
	flags.Func("url", "page to audit", func(value string) error {
		urls = append(urls, value)
		return nil
	})
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	if len(urls) != 1 || flags.NArg() != 0 {
		fmt.Fprintln(stderr, "a11y-sift: supply exactly one --url and no positional arguments")
		flags.Usage()
		return 1
	}

	report, err := audit.CheckURL(context.Background(), urls[0])
	if err != nil {
		fmt.Fprintln(stderr, "a11y-sift:", err)
		return 1
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		fmt.Fprintln(stderr, "a11y-sift: write JSON report:", err)
		return 1
	}
	return 0
}
