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
	tests := []struct {
		name      string
		inputURL  string
		inputBody string
		expected  []string
	}{
		{
			name:      "Happy Path absolute URL",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><a href="https://crawler-test.com"><span>Boot.dev</span></a></body></html>`,
			expected:  []string{"https://crawler-test.com"},
		},
		{
			name:      "Multiple absolute URLs",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><a href="https://crawler-test.com">Home</a><a href="https://example.com/page">Example</a></body></html>`,
			expected:  []string{"https://crawler-test.com", "https://example.com/page"},
		},
		{
			name:      "Absolute URL with attributes",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><a class="link" id="home" href="https://crawler-test.com/home">Home</a></body></html>`,
			expected:  []string{"https://crawler-test.com/home"},
		},
		{
			name:      "Relative URL resolved against base URL",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><a href="/path/one">Path One</a><a href="path/two">Path Two</a></body></html>`,
			expected:  []string{"https://crawler-test.com/path/one", "https://crawler-test.com/path/two"},
		},
		{
			name:      "No links in HTML",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><p>No links here.</p></body></html>`,
			expected:  nil,
		},
		{
			name:      "Empty input body",
			inputURL:  "https://crawler-test.com",
			inputBody: "",
			expected:  nil,
		},
		{
			name:      "Anchor without href is ignored",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><a>No href</a></body></html>`,
			expected:  nil,
		},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Fatalf("Test %v - %s FAIL: couldn't parse input URL: %v", i, tc.name, err)
			}

			actual, err := getURLsFromHTML(tc.inputBody, baseURL)
			if err != nil {
				t.Fatalf("Test %v - %s FAIL: unexpected error: %v", i, tc.name, err)
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected URLs: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetImagesFromHTMLRelative(t *testing.T) {
	tests := []struct {
		name      string
		inputURL  string
		inputBody string
		expected  []string
	}{
		{
			name:      "happy path image",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><img src="/logo.png" alt="Logo"></body></html>`,
			expected:  []string{"https://crawler-test.com/logo.png"},
		},
		{
			name:      "Relative image path without leading slash",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><img src="images/logo.png" alt="Logo"></body></html>`,
			expected:  []string{"https://crawler-test.com/images/logo.png"},
		},
		{
			name:      "Relative image path with base URL path",
			inputURL:  "https://crawler-test.com/blog/post",
			inputBody: `<html><body><img src="images/photo.jpg" alt="Photo"></body></html>`,
			expected:  []string{"https://crawler-test.com/blog/images/photo.jpg"},
		},
		{
			name:      "Parent relative image path",
			inputURL:  "https://crawler-test.com/blog/post",
			inputBody: `<html><body><img src="../logo.png" alt="Logo"></body></html>`,
			expected:  []string{"https://crawler-test.com/logo.png"},
		},
		{
			name:      "Multiple relative images",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><img src="/logo.png" alt="Logo"><img src="images/photo.jpg" alt="Photo"></body></html>`,
			expected:  []string{"https://crawler-test.com/logo.png", "https://crawler-test.com/images/photo.jpg"},
		},
		{
			name:      "Image with attributes",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><img class="hero" id="main" src="/hero.png" alt="Hero"></body></html>`,
			expected:  []string{"https://crawler-test.com/hero.png"},
		},
		{
			name:      "Nested image in HTML",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><div><section><figure><img src="/nested.png" alt="Nested"></figure></section></div></body></html>`,
			expected:  []string{"https://crawler-test.com/nested.png"},
		},
		{
			name:      "Image inside anchor tag",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><a href="/home"><img src="/icon.png" alt="Home"></a></body></html>`,
			expected:  []string{"https://crawler-test.com/icon.png"},
		},
		{
			name:      "Image without src is ignored",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><img alt="No source"></body></html>`,
			expected:  nil,
		},
		{
			name:      "No images in HTML",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><p>No images here.</p></body></html>`,
			expected:  nil,
		},
		{
			name:      "Empty input body",
			inputURL:  "https://crawler-test.com",
			inputBody: "",
			expected:  nil,
		},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Fatalf("Test %v - %s FAIL: couldn't parse input URL: %v", i, tc.name, err)
			}

			actual, err := getImagesFromHTML(tc.inputBody, baseURL)
			if err != nil {
				t.Fatalf("Test %v - %s FAIL: unexpected error: %v", i, tc.name, err)
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected URLs: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestExtractPageData(t *testing.T) {
	tests := []struct {
		name      string
		inputURL  string
		inputBody string
		expected  PageData
	}{
		{
			name:     "Happy path full page",
			inputURL: "https://crawler-test.com",
			inputBody: `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
        <img src="/image1.jpg" alt="Image 1">
    </body></html>`,
			expected: PageData{
				URL:            "https://crawler-test.com",
				Heading:        "Test Title",
				FirstParagraph: "This is the first paragraph.",
				OutgoingLinks:  []string{"https://crawler-test.com/link1"},
				ImageURLs:      []string{"https://crawler-test.com/image1.jpg"},
			},
		},
		{
			name:      "Empty input body",
			inputURL:  "https://crawler-test.com",
			inputBody: "",
			expected: PageData{
				URL:            "https://crawler-test.com",
				Heading:        "",
				FirstParagraph: "",
				OutgoingLinks:  nil,
				ImageURLs:      nil,
			},
		},
		{
			name:      "HTML with no content elements",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><div>Just a div.</div></body></html>`,
			expected: PageData{
				URL:            "https://crawler-test.com",
				Heading:        "",
				FirstParagraph: "",
				OutgoingLinks:  nil,
				ImageURLs:      nil,
			},
		},
		{
			name:      "Falls back to h2 when no h1",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><h2>Sub Title</h2><p>Paragraph text.</p></body></html>`,
			expected: PageData{
				URL:            "https://crawler-test.com",
				Heading:        "Sub Title",
				FirstParagraph: "Paragraph text.",
				OutgoingLinks:  nil,
				ImageURLs:      nil,
			},
		},
		{
			name:     "Main paragraph takes priority over outside paragraph",
			inputURL: "https://crawler-test.com",
			inputBody: `<html><body>
		<p>Outside paragraph.</p>
		<main><p>Main paragraph.</p></main>
	</body></html>`,
			expected: PageData{
				URL:            "https://crawler-test.com",
				Heading:        "",
				FirstParagraph: "Main paragraph.",
				OutgoingLinks:  nil,
				ImageURLs:      nil,
			},
		},
		{
			name:     "Multiple links and images with relative paths",
			inputURL: "https://crawler-test.com/blog/post",
			inputBody: `<html><body>
		<h1>Blog Post</h1>
		<p>Post intro.</p>
		<a href="/home">Home</a>
		<a href="related">Related</a>
		<img src="/logo.png" alt="Logo">
		<img src="../images/photo.jpg" alt="Photo">
	</body></html>`,
			expected: PageData{
				URL:            "https://crawler-test.com/blog/post",
				Heading:        "Blog Post",
				FirstParagraph: "Post intro.",
				OutgoingLinks:  []string{"https://crawler-test.com/home", "https://crawler-test.com/blog/related"},
				ImageURLs:      []string{"https://crawler-test.com/logo.png", "https://crawler-test.com/images/photo.jpg"},
			},
		},
		{
			name:      "Anchor without href and image without src are ignored",
			inputURL:  "https://crawler-test.com",
			inputBody: `<html><body><a>No href</a><img alt="No source"></body></html>`,
			expected: PageData{
				URL:            "https://crawler-test.com",
				Heading:        "",
				FirstParagraph: "",
				OutgoingLinks:  nil,
				ImageURLs:      nil,
			},
		},
		{
			name:      "Invalid URL returns empty PageData",
			inputURL:  "http://[::1",
			inputBody: `<html><body><h1>Test Title</h1><p>Paragraph.</p></body></html>`,
			expected:  PageData{},
		},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := extractPageData(tc.inputBody, tc.inputURL)
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected PageData: %+v, actual: %+v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
