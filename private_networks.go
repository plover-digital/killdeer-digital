package main

import (
	"bytes"
	_ "embed"
	"html/template"
	"net/http"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

const privateNetworksMarkdown = "static/docs/private-networks.md"

//go:embed static/docs/private-networks.html
var privateNetworksTemplate string

func newPrivateNetworksHandler() (http.Handler, error) {
	source, err := staticFiles.ReadFile(privateNetworksMarkdown)
	if err != nil {
		return nil, err
	}

	markdown := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	)
	var fragment bytes.Buffer
	if err := markdown.Convert(source, &fragment); err != nil {
		return nil, err
	}

	pageTemplate, err := template.New("private-networks").Parse(privateNetworksTemplate)
	if err != nil {
		return nil, err
	}
	var page bytes.Buffer
	// Goldmark omits raw HTML with its default renderer options.
	if err := pageTemplate.Execute(&page, template.HTML(fragment.String())); err != nil {
		return nil, err
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store, max-age=0")
		http.ServeContent(w, r, "private-networks.html", time.Time{}, bytes.NewReader(page.Bytes()))
	}), nil
}

func handlePrivateNetworksMarkdown(w http.ResponseWriter, r *http.Request) {
	serveEmbeddedFile(w, r, privateNetworksMarkdown, "text/markdown; charset=utf-8")
}
