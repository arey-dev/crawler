package main

import (
	"net/http"
	"time"
	"io"
	"fmt"
	"strings"
)

func getHTML(rawURL string) (string, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", rawURL, nil)
	req.Header.Add("User-Agent", "TigerCrawler/1.0")
	if err != nil {
		return "", fmt.Errorf("Something went wrong: %w", err)
	}

	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("Something went wrong with the request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode > 399 {
		return "", fmt.Errorf("failed to get a response: %s", res.Status)
	}

	contentType := res.Header.Get("Content-Type")
	if !strings.Contains(contentType, "text/html") {
		return "", fmt.Errorf("got non-HTML response: %s", contentType)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "", fmt.Errorf("Something went while parsing the response body: %w", err)
	}

	return string(body), nil
}
