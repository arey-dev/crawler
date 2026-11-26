package main

import(
	"strings"
  "net/url"
	"fmt"
)

func normalizeURL(rawURL string) (string, error) {

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("couldn't normalize URL: %w", err)
	}

	fullPath := parsedURL.Host + parsedURL.Path
	fullPath = strings.ToLower(fullPath)
	fullPath = strings.TrimRight(fullPath, "/")

	return fullPath, nil
}

