package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("no website provided")
		os.Exit(1)
	}

	if len(os.Args) < 4  {
		fmt.Println("max pages or/and max concurrency is not provided")
		os.Exit(1)
	}

	if len(os.Args) > 4 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	baseURL, err := url.Parse(os.Args[1])
	if err != nil {
		fmt.Printf("Unable to parse base URL: %s", os.Args[1])
		os.Exit(1)
	}

	maxPages, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Printf("Provided argument for max pages must be a number")
		os.Exit(1)
	}

	maxConcurrency, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Printf("Provided argument for max concurrency must be a number")
		os.Exit(1)
	}

	fmt.Printf("starting crawl of : %s\n", baseURL.Hostname())
	cfg := config{
		baseURL: baseURL,
		pages: make(map[string]PageData),
		maxPages: maxPages,
		mu: &sync.Mutex{},
		wg: &sync.WaitGroup{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
	}

	cfg.wg.Add(1)
	go cfg.crawlPage(os.Args[1])
	cfg.wg.Wait()


	fmt.Printf("%d pages crawled:\n", len(cfg.pages))
	for page := range cfg.pages {
		fmt.Printf("- %v\n", page,)
	}
}


