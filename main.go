package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("no website provided")
		os.Exit(1)
	}

	if len(os.Args) > 2 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	baseURL := os.Args[1]
	fmt.Printf("starting crawl of : %s\n", baseURL)
	pages := make(map[string]int)
	crawlPage(baseURL, baseURL, pages)

	for page, count := range pages {
		fmt.Printf("Page: %s, Count: %d\n", page, count)
	}
}


