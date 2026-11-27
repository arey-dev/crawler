package main

import (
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