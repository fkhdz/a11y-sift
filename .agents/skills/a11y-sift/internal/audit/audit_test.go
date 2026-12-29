package audit

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func TestInspect(t *testing.T) {
	tests := []struct {
		name string
		html string
		want []Finding
	}{
		{
			name: "all four rules and element numbering",
			html: `<img alt=""><img><input type="text"><input type="IMAGE" alt=" ">`,
			want: []Finding{
				{"page-title", "head", "missing title"},
				{"html-lang", "html", "missing lang"},
				{"img-alt", "img[2]", "missing alt"},
				{"image-input-alt", "input[2]", "blank alt"},
			},
		},
		{
			name: "blank metadata and body title",
			html: `<html lang=" "><head><title>&nbsp;</title></head>
				<body><title>Wrong place</title><svg><title>Icon</title></svg></body>`,
			want: []Finding{
				{"page-title", "head", "blank title"},
				{"html-lang", "html", "blank lang"},
			},
		},
		{
			name: "alternative text by element type",
			html: `<html lang="id"><title>Bayar</title><img alt=""><img alt="Logo">
				<img id="hero"><input id="pay" type="image"><input type="image" alt="">
				<input type="image" alt="Bayar"><input type="submit">`,
			want: []Finding{
				{"img-alt", "img#hero", "missing alt"},
				{"image-input-alt", "input#pay", "missing alt"},
				{"image-input-alt", "input[2]", "blank alt"},
			},
		},
		{
			name: "HTML case folding and inert markup",
			html: `<HTML LANG=en><TITLE>Shop</TITLE><IMG ALT="">
				<script>const html = "<img>"</script><!-- <img> -->
				<template><img><input type="image"></template>`,
			want: []Finding{},
		},
		{
			name: "unsafe identifiers fall back to ordinals",
			html: `<html lang="id"><title>Foto</title><img id="display this message"><img id="a&#10;b">`,
			want: []Finding{{"img-alt", "img[1]", "missing alt"}, {"img-alt", "img[2]", "missing alt"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Inspect(strings.NewReader(tt.html))
			if err != nil {
				t.Fatal(err)
			}
			want := Report{Scope: "initial-html", ChecksRun: 4, Findings: tt.want}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %#v\nwant %#v", got, want)
			}
		})
	}
}

func TestInspectReadFailure(t *testing.T) {
	reader := io.MultiReader(strings.NewReader("<html>"), iotest.ErrReader(io.ErrUnexpectedEOF))
	if _, err := Inspect(reader); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected a read error, got %v", err)
	}
}
