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
	h1present := doc.Find("h1").Length()
	h2present := doc.Find("h2").Length()
	if h1present == 1 {
		return doc.Find("h1").Text()
	}
	if h1present == 0 && h2present == 1 {
		return doc.Find("h2").Text()
	}
	return ""
}

func getFirstParagraphFromHTML(html string) string {
	return ""
}
