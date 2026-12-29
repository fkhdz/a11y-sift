// Package audit checks the initial HTML of a single page, without running scripts.
package audit

import (
	"fmt"
	"io"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// Report is the JSON contract consumed by the agent.
type Report struct {
	Scope     string    `json:"scope"`
	ChecksRun int       `json:"checksRun"`
	Findings  []Finding `json:"findings"`
}

// Finding identifies one structural issue without returning the source HTML.
type Finding struct {
	Rule     string `json:"rule"`
	Location string `json:"location"`
	Evidence string `json:"evidence"`
}

// Inspect reports document metadata first, then images in document order.
func Inspect(reader io.Reader) (Report, error) {
	doc, err := html.Parse(reader)
	if err != nil {
		return Report{}, fmt.Errorf("parse HTML: %w", err)
	}
	report := Report{Scope: "initial-html", ChecksRun: 4, Findings: []Finding{}}
	root := childElement(doc, "html")
	if root == nil {
		return Report{}, fmt.Errorf("parse HTML: missing document element")
	}
	if issue := titleIssue(childElement(root, "head")); issue != "" {
		report.add("page-title", "head", issue)
	}
	if issue := attributeIssue(root, "lang", true); issue != "" {
		report.add("html-lang", "html", issue)
	}
	checkImages(root, &report)
	return report, nil
}

func (r *Report) add(rule, location, evidence string) {
	r.Findings = append(r.Findings, Finding{Rule: rule, Location: location, Evidence: evidence})
}

func childElement(parent *html.Node, name string) *html.Node {
	for child := range parent.ChildNodes() {
		if child.Type == html.ElementNode && child.Namespace == "" && child.Data == name {
			return child
		}
	}
	return nil
}

func titleIssue(head *html.Node) string {
	if head == nil {
		return "missing title"
	}
	issue := "missing title"
	for child := range head.ChildNodes() {
		if child.Type != html.ElementNode || child.Data != "title" || child.Namespace != "" {
			continue
		}
		issue = "blank title"
		for text := range child.ChildNodes() {
			if text.Type == html.TextNode && strings.TrimSpace(text.Data) != "" {
				return ""
			}
		}
	}
	return issue
}

func attribute(n *html.Node, name string) (string, bool) {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == name {
			return a.Val, true
		}
	}
	return "", false
}

func attributeIssue(n *html.Node, name string, requireText bool) string {
	value, present := attribute(n, name)
	if !present {
		return "missing " + name
	}
	if requireText && strings.TrimSpace(value) == "" {
		return "blank " + name
	}
	return ""
}

// Restrict the page-derived part of the report to short, simple identifiers.
var simpleID = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,63}$`)

func location(n *html.Node, ordinal int) string {
	if id, ok := attribute(n, "id"); ok && simpleID.MatchString(id) {
		return n.Data + "#" + id
	}
	return fmt.Sprintf("%s[%d]", n.Data, ordinal)
}

func walkElements(n *html.Node, visit func(*html.Node)) {
	if n.Type != html.ElementNode {
		return
	}
	if n.Namespace == "" {
		if n.Data == "template" {
			return // Template contents are inert until instantiated.
		}
		visit(n)
	}
	for child := range n.ChildNodes() {
		walkElements(child, visit)
	}
}

func checkImages(root *html.Node, report *Report) {
	var images, inputs int
	walkElements(root, func(n *html.Node) {
		switch n.Data {
		case "img":
			images++
			if issue := attributeIssue(n, "alt", false); issue != "" {
				report.add("img-alt", location(n, images), issue)
			}
		case "input":
			inputs++
			if kind, _ := attribute(n, "type"); !strings.EqualFold(kind, "image") {
				return
			}
			if issue := attributeIssue(n, "alt", true); issue != "" {
				report.add("image-input-alt", location(n, inputs), issue)
			}
		}
	})
}
