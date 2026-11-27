package main

import (
	"fmt"
	"net/url"
)

func (cfg *config) crawlPage(rawCurrentURL string) {
    cfg.concurrencyControl <- struct{}{}

    defer func() {
		cfg.wg.Done()
        <-cfg.concurrencyControl
    }()

	if cfg.ShouldStopCrawling() {
		return
	}

	rcURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("Unable to parse current raw url: %s\n", rawCurrentURL)
		return
	}

	if cfg.baseURL.Hostname() != rcURL.Hostname() {
		return
	}

	normalizedURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Println(err)
		return
	}

	if cfg.AddPageVisit(normalizedURL) {
		return
	}

	fmt.Printf("fetching: %s...\n", rawCurrentURL)
	html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Println(err)
		return 
	}

	extractedPage := extractPageData(html, rawCurrentURL)

	cfg.mu.Lock()
	cfg.pages[normalizedURL] = extractedPage
	cfg.mu.Unlock()

	for _, url := range extractedPage.OutgoingLinks {
		cfg.wg.Add(1)
		go cfg.crawlPage(url)
	}
}
