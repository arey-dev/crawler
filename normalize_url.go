package main

import(
	"strings"
  "net/url"
	"errors"
)

func normalizeURL(u string) (string, error) {

	if res, err := url.Parse(u); err != nil || res.Hostname() == "" {
		return "", errors.New("Couldn't parse URL")
	}

	u = strings.ToLower(u)
	u = strings.TrimPrefix(u, "https://")
	u = strings.TrimPrefix(u, "http://")
	u = strings.TrimRight(u, "/")

	return u, nil
}
