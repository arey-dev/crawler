package main

import (
	"fmt"
	"net/url"
)

func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	rbURL, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("Unable to parse raw base url: %s", rawBaseURL)
		return 
	}

	rcURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("Unable to parse current raw url: %s", rawCurrentURL)
		return
	}

	if rbURL.Hostname() != rcURL.Hostname() {
		return
	}

	normalizedURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		return
	}

	if pages[normalizedURL] >= 1 {
		pages[normalizedURL]++
		return
	}

	pages[normalizedURL]++

	fmt.Printf("fetching: %s...\n", rawCurrentURL)
	html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Println(err)
		return 
	}

	urls, err := getURLsFromHTML(html, rcURL)
	if err != nil {
		fmt.Println(err)
		return 
	}

	for _, url := range urls {
		crawlPage(rawBaseURL, url, pages)
	}

}