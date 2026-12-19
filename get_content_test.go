package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestGetHeadingFromHTMLBasic(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Happy Path h1",
			input:    "<html><body><h1>Test Title</h1></body></html>",
			expected: "Test Title",
		},
		{
			name:     "Empty String",
			input:    "",
			expected: "",
		},
		{
			name:     "Missing headers in HTML",
			input:    "This is some text",
			expected: "",
		},
		{
			name:     "HTML with missing headers",
			input:    "html> My HTML scraper </html>",
			expected: "",
		},
		{
			name:     "Happy Path h2",
			input:    "<html><body><h2>Test Title</h2></body></html>",
			expected: "Test Title",
		},
		{
			name:     "Stuff in the header",
			input:    `<h1 class="title">Welcome</h1>`,
			expected: "Welcome",
		},
		{
			name:     "Empty h1 but full h2",
			input:    "<h1></h1><h2>This is some text</h2>",
			expected: "",
		},
		{
			name:     "Nested h1 tags",
			input:    "<h1>This is some text<h1>More Text</h1></h1>",
			expected: "This is some text",
		},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getHeadingFromHTML(tc.input)
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected Text: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTMLMainPriority(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Main paragraph overrides outside paragraph",
			input:    `<html><body><p>Outside paragraph.</p><main><p>Main paragraph.</p></main></body></html>`,
			expected: "Main paragraph.",
		},
		{
			name:     "No main returns first paragraph",
			input:    `<html><body><p>First paragraph.</p><p>Second paragraph.</p></body></html>`,
			expected: "First paragraph.",
		},
		{
			name:     "Empty String",
			input:    "",
			expected: "",
		},
		{
			name:     "Missing paragraphs in HTML",
			input:    "This is some text",
			expected: "",
		},
		{
			name:     "HTML without paragraphs",
			input:    `<html><body><div>No paragraph here.</div></body></html>`,
			expected: "",
		},
		{
			name:     "Main without paragraphs falls back to outside paragraph",
			input:    `<html><body><p>Outside paragraph.</p><main><div>No paragraph here.</div></main></body></html>`,
			expected: "Outside paragraph.",
		},
		{
			name:     "Multiple paragraphs in main returns first",
			input:    `<html><body><main><p>First main paragraph.</p><p>Second main paragraph.</p></main></body></html>`,
			expected: "First main paragraph.",
		},
		{
			name:     "Empty paragraph in main falls back to first paragraph",
			input:    `<html><body><p>Outside paragraph.</p><main><p></p></main></body></html>`,
			expected: "Outside paragraph.",
		},
		{
			name:     "Paragraph with attributes",
			input:    `<html><body><main><p class="lead" id="intro">Welcome to the page.</p></main></body></html>`,
			expected: "Welcome to the page.",
		},
		{
			name:     "Nested paragraph in main",
			input:    `<html><body><main><div><section><p>Nested paragraph.</p></section></div></main></body></html>`,
			expected: "Nested paragraph.",
		},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.input)
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected Text: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetURLsFromHTMLAbsolute(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><a href="https://crawler-test.com"><span>Boot.dev</span></a></body></html>`

	baseURL, err := url.Parse(inputURL)
	if err != nil {
		t.Errorf("couldn't parse input URL: %v", err)
		return
	}

	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://crawler-test.com"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}
