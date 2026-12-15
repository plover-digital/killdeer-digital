package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestPrivateNetworksGuideAnchors(t *testing.T) {
	source, err := staticFiles.ReadFile(privateNetworksMarkdown)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := newPrivateNetworksHandler()
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/docs/private-networks", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("guide returned status %d", response.Code)
	}
	page := response.Body.String()

	headingID := regexp.MustCompile(`<h[1-6] id="([^"]*)"`)
	headings := make(map[string]bool)
	for _, match := range headingID.FindAllStringSubmatch(page, -1) {
		if headings[match[1]] {
			t.Errorf("duplicate heading ID %q", match[1])
		}
		headings[match[1]] = true
	}
	for _, id := range []string{"configuring-a-gateway-by-hand", "limits", "billing"} {
		if !headings[id] {
			t.Errorf("missing product-linked heading ID %q", id)
		}
	}

	fragmentLink := regexp.MustCompile(`\]\(#([^\s)]+)\)`)
	for _, match := range fragmentLink.FindAllStringSubmatch(string(source), -1) {
		id := match[1]
		if !headings[id] {
			t.Errorf("in-page link #%s has no matching heading", id)
		}
		if !strings.Contains(page, `href="#`+id+`"`) {
			t.Errorf("in-page link #%s was not rendered", id)
		}
	}
}
