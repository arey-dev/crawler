package main

import (
	"strings"
	"net/url"

	"github.com/PuerkitoBio/goquery"
)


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


func getURLsFromHTML(htmlBody string, baseUrl *url.URL) ([]string, error) {
	return []string{}, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	return []string{}, nil
}
