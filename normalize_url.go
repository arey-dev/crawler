package main

import(
	"strings"
  "net/url"
	"fmt"

	"github.com/PuerkitoBio/goquery"
)

func normalizeURL(rawURL string) (string, error) {

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("couldn't parse URL: %w", err)
	}

	fullPath := parsedURL.Host + parsedURL.Path
	fullPath = strings.ToLower(fullPath)
	fullPath = strings.TrimRight(fullPath, "/")

	return fullPath, nil
}

func getHeadingFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))

	if err != nil {
		return ""
	}

	h1 := doc.Find("h1").Text()

	if h1 == "" {
		return doc.Find("h2").Text()
	}
	
	return h1
}

func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	
	if err != nil {
		return  ""
	}

	p := doc.Find("main").Find("p").First().Text()

	if p == "" {
		return doc.Find("p").First().Text()
	}

	return p
}
