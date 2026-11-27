package main

import "net/url"

type PageData struct {
	URL            string   `json:"url"`
	Heading        string	`json:"heading"`
	FirstParagraph string	`json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string	`json:"image_urls"`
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