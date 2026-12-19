package main

import (
	"fmt"
	"strings"
)

func getHeadingFromHTML(html string) string {
	fmt.Println(html)
	if !strings.Contains(html, "<h1>") && !strings.Contains(html, "<h2>") {
		return ""
	}
	var start, end string
	if strings.Contains(html, "<h1>") {
		start = "<h1>"
		end = "</h1>"
	} else if strings.Contains(html, "<h2>") {
		start = "<h2>"
		end = "</h2>"
	}
	text, err := extractHeadingFromHTML(start, end, html)
	if err == false {
		return ""
	}
	return text
}

func extractHeadingFromHTML(heading, footer, html string) (string, bool) {
	startIndex := strings.Index(html, heading)
	if startIndex == -1 {
		return "", false
	}
	startIndex += len(heading)
	endIndex := strings.Index(html[startIndex:], footer)
	if endIndex == -1 {
		return "", false
	}
	result := html[startIndex : startIndex+endIndex]
	return result, true
}

func getFirstParagraphFromHTML(html string) string {
	return ""
}
