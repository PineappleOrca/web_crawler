package main

import (
	"fmt"
	"net/url"
)

func normalizeURL(rawURL string) (string, error) {
	fmt.Println("Normalizing URL")
	if len(rawURL) == 0 {
		return "", fmt.Errorf("Empty URL!")
	}
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	finalURL := parsedURL.Host + parsedURL.Path
	fmt.Printf("%v , %v\n", parsedURL.Host, parsedURL.Path)
	if parsedURL.Host == "" {
		return "", fmt.Errorf("Malformed URL!")
	}
	return finalURL, nil
}
