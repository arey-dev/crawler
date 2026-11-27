package main

import "net/url"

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