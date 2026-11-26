package main

import (
	"fmt"
	"net/url"
	"sync"
)

type config struct {
	pages              map[string]PageData
	maxPages           int
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg 				   *sync.WaitGroup
}

func (cfg *config) crawlPage(rawCurrentURL string) {
	defer cfg.wg.Done()

    cfg.concurrencyControl <- struct{}{}

    defer func() {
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

func (cfg *config) AddPageVisit(normalizedURL string) bool {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	if _, ok := cfg.pages[normalizedURL]; ok {
		return true
	}

	if len(cfg.pages) >= cfg.maxPages {
		return false
	}

	cfg.pages[normalizedURL] = PageData{}

	return false
}

func (cfg *config) ShouldStopCrawling() bool {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	if len(cfg.pages) >= cfg.maxPages {
		return true
	}

	return false
}