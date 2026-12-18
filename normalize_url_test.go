package main

import (
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name      string
		inputURL  string
		expected  string
		expectErr bool
	}{
		{
			name:      "remove scheme",
			inputURL:  "https://www.boot.dev/blog/path",
			expected:  "www.boot.dev/blog/path",
			expectErr: false,
		},
		{
			name:      "empty URL",
			inputURL:  "",
			expected:  "",
			expectErr: true,
		},
		{
			name:      "Malformed URL!",
			inputURL:  "httpsgoogle.com/",
			expected:  "",
			expectErr: true,
		},
		{
			name:      "No Path specified",
			inputURL:  "https://www.cricinfo.com",
			expected:  "www.cricinfo.com",
			expectErr: false,
		},
		{
			name:      "HTTP vs HTTPS",
			inputURL:  "http://www.boot.dev/blog/path",
			expected:  "www.boot.dev/blog/path",
			expectErr: false,
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeURL(tc.inputURL)
			if err != nil && !tc.expectErr {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}
			if err == nil && tc.expectErr {
				t.Errorf("Test %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
				return
			}
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
