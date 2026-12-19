package main

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getHeadingFromHTML(html string) string {
	parsed := strings.NewReader(html)
	doc, err := goquery.NewDocumentFromReader(parsed)
	if err != nil {
		return ""
	}
	h1present := doc.Find("h1").Length()
	h2present := doc.Find("h2").Length()
	if h1present >= 1 {
		return doc.Find("h1").First().Text()
	}
	if h1present == 0 && h2present >= 1 {
		return doc.Find("h2").First().Text()
	}
	return ""
}

func getFirstParagraphFromHTML(html string) string {
	parsed := strings.NewReader(html)
	doc, err := goquery.NewDocumentFromReader(parsed)
	if err != nil {
		return ""
	}
	mainSearch := doc.Find("main")
	extract := mainSearch.Find("p").First().Text()
	if extract == "" {
		return doc.Find("p").First().Text()
	}
	return extract
}

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	fmt.Println(htmlBody)
	fmt.Println(baseURL)
	return make([]string, 0), nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	fmt.Println(htmlBody)
	fmt.Println(baseURL)
	return make([]string, 0), nil
}
