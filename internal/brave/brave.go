package brave

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"

	"github.com/Mayakarsa-id/serp/internal/serp"
)

var (
	urlRegex     = regexp.MustCompile(`<div class="result-content [^"]+"><a href="([^"]+)" target="_self"[^>]*?>`)
	titleRegex   = regexp.MustCompile(`<div class="title search-snippet-title [^"]+" title="([^"]+)">.*?<\/div>`)
	snippetRegex = regexp.MustCompile(`<div class="generic-snippet[^"]+"><div class="content [^"]+">(.*?)<\/div>`)

	strong1Regex = regexp.MustCompile(`<(\/?strong)>`)
	strong2Regex = regexp.MustCompile(`\\u003c(\/?strong)>`)
)

func buildURL(keyword string, offset int8) string {
	return fmt.Sprintf(
		"https://search.brave.com/search?q=%s&source=web&offset=%d",
		url.QueryEscape(keyword),
		offset,
	)
}

func parseItems(body string) []serp.SerpItem {
	urls := urlRegex.FindAllStringSubmatch(body, -1)
	titles := titleRegex.FindAllStringSubmatch(body, -1)
	snippets := snippetRegex.FindAllStringSubmatch(body, -1)

	n := serp.Min([]int{len(urls), len(titles), len(snippets)})
	items := make([]serp.SerpItem, n)

	for i := 0; i < n; i++ {
		items[i] = serp.SerpItem{
			Url:   safeExtract(urls[i], 1),
			Title: safeExtract(titles[i], 1),
			Snippet: serp.CleanSnippet(
				safeExtract(snippets[i], 1),
				strong1Regex,
				strong2Regex,
			),
		}
	}

	return items
}

func safeExtract(match []string, idx int) string {
	if len(match) > idx {
		return match[idx]
	}
	return ""
}

func buildNext(offset int8) (bool, string) {
	next := int(offset) + 1

	return true, strconv.Itoa(next)
}

func Search(keyword string, offset int8) (serp.SerpResponse, error) {
	searchURL := buildURL(keyword, offset)

	body, err := serp.Request(
		http.MethodGet,
		searchURL,
		nil,
		map[string]string{
			"Content-Type": "application/x-www-form-urlencoded",
		},
	)
	if err != nil {
		return serp.SerpResponse{}, err
	}

	items := parseItems(body)
	hasNext, next := buildNext(offset)

	return serp.SerpResponse{
		Items:   items,
		HasNext: hasNext,
		Next:    next,
	}, nil
}
