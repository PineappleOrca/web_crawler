package main

import (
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

/*
func TestGetFirstParagraphFromHTMLMainPriority(t *testing.T) {
	inputBody := `<html><body>
		<p>Outside paragraph.</p>
		<main>
			<p>Main paragraph.</p>
		</main>
	</body></html>`
	actual := getFirstParagraphFromHTML(inputBody)
	expected := "Main paragraph."

	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}
*/
