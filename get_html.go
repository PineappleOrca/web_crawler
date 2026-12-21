package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type config struct {
	pages              map[string]PageData
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
}

func getHTML(rawURL string) (string, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		fmt.Printf("Error making request to %v, with error :%v \n", rawURL, err)
		return "", fmt.Errorf("Error Code: %v \n", http.StatusBadRequest)
	}
	req.Header.Set("User-Agent", "BootCrawler/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("Error fetching response with error: %v \n", err)
	}
	defer resp.Body.Close()
	contentType := resp.Header.Get("Content-Type")
	if !strings.Contains(contentType, "text/html") {
		return "", fmt.Errorf("The text is not text/html!")
	}
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	parsedURL, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("Error parsing URL with error: %v \n", err)
		return
	}
	parsedCurrentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error Parsing Current URL: %v \n", err)
	}
	if parsedURL.Hostname() != parsedCurrentURL.Hostname() {
		return
	}
	normalizedURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error Normalizing URL with Error: %v \n", err)
	}

	if count, ok := pages[normalizedURL]; ok {
		pages[normalizedURL] = count + 1
		return
	}
	pages[normalizedURL] = 1
	normalizedURL_html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error Fetching HTML for URL: %v with Error: %v \n", rawCurrentURL, err)
	}
	fmt.Printf("Fetching Data From: %v \n", rawCurrentURL)
	fmt.Printf("Content: %v \n", normalizedURL_html)
	fmt.Printf("\n")

	urls, err := getURLsFromHTML(rawCurrentURL, parsedURL)
	if err != nil {
		fmt.Printf("Error fetching URLs from HTML with error: %v \n", err)
	}
	for _, u := range urls {
		crawlPage(rawBaseURL, u, pages)
	}
}

func (cfg *config) crawlConcurrentPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {

	parsedURL, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("Error parsing URL with error: %v \n", err)
		return
	}
	parsedCurrentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error Parsing Current URL: %v \n", err)
	}
	if parsedURL.Hostname() != parsedCurrentURL.Hostname() {
		return
	}
	normalizedURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error Normalizing URL with Error: %v \n", err)
	}

	if count, ok := pages[normalizedURL]; ok {
		pages[normalizedURL] = count + 1
		return
	}
	pages[normalizedURL] = 1
	normalizedURL_html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error Fetching HTML for URL: %v with Error: %v \n", rawCurrentURL, err)
	}
	fmt.Printf("Fetching Data From: %v \n", rawCurrentURL)
	fmt.Printf("Content: %v \n", normalizedURL_html)
	fmt.Printf("\n")

	urls, err := getURLsFromHTML(rawCurrentURL, parsedURL)
	if err != nil {
		fmt.Printf("Error fetching URLs from HTML with error: %v \n", err)
	}
	for _, u := range urls {
		crawlPage(rawBaseURL, u, pages)
	}
}

func (cfg *config) addPageVisit(normalizedURL string) (shouldVisit bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	_, ok := cfg.pages[normalizedURL]
	if ok {
		return true
	}
	cfg.pages[normalizedURL] = PageData{}
	return false
}
