package search

import (
	"github.com/go-rod/rod"
)

func CollectProfiles(page *rod.Page, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 5
	}

	links := []string{}

	elements, err := page.Elements("a[href*='/in/']")
	if err != nil {
		return nil, err
	}

	for i, el := range elements {
		if i >= limit {
			break
		}

		href, err := el.Property("href")
		if err != nil {
			continue // Skip elements where we can't get the href
		}

		if href.Str() != "" {
			links = append(links, href.Str())
		}
	}

	return links, nil
}
