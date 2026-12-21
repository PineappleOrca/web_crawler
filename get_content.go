package main

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

/*
	type PageData struct {
		URL            string
		Heading        string
		FirstParagraph string
		OutgoingLinks  []string
		ImageURLs      []string
	}
*/
type PageData struct {
	URL            string   `json:"url"`
	Heading        string   `json:"heading"`
	FirstParagraph string   `json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string `json:"image_urls"`
}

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
	parsedURL := strings.NewReader(htmlBody)
	doc, err := goquery.NewDocumentFromReader(parsedURL)
	if err != nil {
		return make([]string, 0), err
	}
	var foundURLs []string
	doc.Find("a[href]").Each(func(_ int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return
		}
		parse, err := url.Parse(href)
		if err != nil {
			return
		}
		extractedURL := baseURL.ResolveReference(parse)
		foundURLs = append(foundURLs, extractedURL.String())
	})
	return foundURLs, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	parsedURL := strings.NewReader(htmlBody)
	doc, err := goquery.NewDocumentFromReader(parsedURL)
	if err != nil {
		return make([]string, 0), err
	}
	var foundImages []string
	doc.Find("img[src]").Each(func(_ int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if !exists {
			return
		}
		parse, err := url.Parse(src)
		if err != nil {
			return
		}
		extractedImage := baseURL.ResolveReference(parse)
		foundImages = append(foundImages, extractedImage.String())
	})
	return foundImages, nil
}

func extractPageData(html, pageURL string) PageData {
	var extractedData PageData
	parsedURL, err := url.Parse(pageURL)
	if err != nil {
		return PageData{}
	}
	extractedData.URL = pageURL
	extractedData.FirstParagraph = getFirstParagraphFromHTML(html)
	extractedData.Heading = getHeadingFromHTML(html)
	extractedData.ImageURLs, err = getImagesFromHTML(html, parsedURL)
	extractedData.OutgoingLinks, err = getURLsFromHTML(html, parsedURL)
	return extractedData
}
