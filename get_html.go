package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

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

func (cfg *config) crawlPage(rawCurrentURL string) {
	cfg.concurrencyControl <- struct{}{}
	defer func() {
		<-cfg.concurrencyControl
		cfg.wg.Done()
	}()
	cfg.mu.Lock()
	if len(cfg.pages) >= cfg.maxPages {
		cfg.mu.Unlock()
		return
	}
	cfg.mu.Unlock()

	parsedCurrentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error Parsing Current URL: %v \n", err)
		return
	}
	if cfg.baseURL.Hostname() != parsedCurrentURL.Hostname() {
		return
	}
	normalizedURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error Normalizing URL with Error: %v \n", err)
	}

	if !cfg.addPageVisit(normalizedURL) {
		return
	}
	normalizedURL_html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("Error Fetching HTML for URL: %v with Error: %v \n", rawCurrentURL, err)
		return
	}
	pageData := extractPageData(normalizedURL_html, rawCurrentURL)
	cfg.mu.Lock()
	cfg.pages[normalizedURL] = pageData
	cfg.mu.Unlock()
	fmt.Printf("Fetching Data From: %v \n", rawCurrentURL)
	fmt.Printf("Content: %v \n", normalizedURL_html)
	fmt.Printf("\n")

	for _, u := range pageData.OutgoingLinks {
		cfg.wg.Add(1)
		go cfg.crawlPage(u)
	}
}
