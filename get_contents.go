package main

import (
	"strings"
	"net/url"

	"github.com/PuerkitoBio/goquery"
)

type PageData struct {
	URL            string
	Heading        string
	FirstParagraph string
	OutgoingLinks  []string
	ImageURLs      []string
}

func extractPageData(html, pageURL string) PageData {
	url, err := url.Parse(pageURL)

	if err != nil || pageURL == "" {
		return PageData{}
	}

	outgoingLinks, _ := getURLsFromHTML(html, url)
	imageUrls, _ := getImagesFromHTML(html, url)
	
	pageData := PageData{
		URL: pageURL,
		Heading: getHeadingFromHTML(html),
		FirstParagraph: getFirstParagraphFromHTML(html),
		OutgoingLinks: outgoingLinks,
		ImageURLs: imageUrls,
	}

	return pageData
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


func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	urls := make([]string, 0)
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))

	if err != nil {
		return []string{}, err
	}

	doc.Find("a[href]").Each(func(_ int, s *goquery.Selection) {
		href, _ := s.Attr("href")
		parsedHref, err := url.Parse(href)

		if err == nil && href != ""  {
			resolved := baseURL.ResolveReference(parsedHref)
			urls = append(urls, resolved.String())
		}
	})


	return urls, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	urls := make([]string, 0)
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))

	if err != nil {
		return []string{}, err
	}

	doc.Find("img[src]").Each(func(_ int, s *goquery.Selection) {
		src, _ := s.Attr("src")
		parsedSrc, err := url.Parse(src)

		if err == nil && src != ""  {
			resolved := baseURL.ResolveReference(parsedSrc)
			urls = append(urls, resolved.String())
		}
	})


	return urls, nil
}
