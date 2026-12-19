package main

import (
	"testing"
)

func TestGetHeadingFromHTMLBasic(t *testing.T) {
	//inputBody := "<html><body><h1>Test Title</h1></body></html>"
	inputBody := "This is some text"
	actual := getHeadingFromHTML(inputBody)
	//expected := "Test Title"
	expected := ""
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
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
