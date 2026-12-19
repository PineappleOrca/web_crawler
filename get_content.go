package main

import (
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getHeadingFromHTML(html string) string {
	fmt.Println(html)
	parsed := strings.NewReader(html)
	doc, err := goquery.NewDocumentFromReader(parsed)
	if err != nil {
		return ""
	}
	text := doc.Find("h1").Text()
	if text == "" {
		return doc.Find("h2").Text()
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
