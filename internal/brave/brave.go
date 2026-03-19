package brave

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"

	"github.com/Mayakarsa-id/serp/internal/serp"
)

var (
	urlRegex *regexp.Regexp		= regexp.MustCompile(`<div class="result-content [^"]+"><a href="([^"]+)" target="_self"[^>]*?>`)
	titleRegex *regexp.Regexp	= regexp.MustCompile(`<div class="title search-snippet-title [^"]+" title="([^"]+)">.*?<\/div>`)
	snippetRegex *regexp.Regexp	= regexp.MustCompile(`<div class="generic-snippet[^"]+"><div class="content [^"]+">(.*?)<\/div>`)

	strong1Regex *regexp.Regexp	= regexp.MustCompile(`<(\/?strong)>`)
	strong2Regex *regexp.Regexp	= regexp.MustCompile(`\\u003c(\/?strong)>`)
)

func Search(keyword string, offset int) ([]serp.SerpItem, error) {
	var searchUrl string = fmt.Sprintf(
		"https://search.brave.com/search?q=%s&source=web&offset=%d",
		url.QueryEscape(keyword),
		offset,
	)

	var body string
	err := serp.Request(
		http.MethodGet,
		searchUrl,
		nil,
		map[string]string{
			"Content-Type": "application/x-www-form-urlencoded",
		},
		&body,
	)
	if err != nil {
		return nil, err
	}

	urls := urlRegex.FindAllStringSubmatch(body, -1)
	titles := titleRegex.FindAllStringSubmatch(body, -1)
	snippets := snippetRegex.FindAllStringSubmatch(body, -1)

	n := serp.Min([]int{len(urls), len(titles), len(snippets)})
	results := make([]serp.SerpItem, 0, n)

	for i := 0; i < n; i++ {
		results = append(results, serp.SerpItem{
			Url:     urls[i][1],
			Title:   titles[i][1],
			Snippet: serp.CleanSnippet(snippets[i][1], strong1Regex, strong2Regex),
		})
	}

	return results, nil
}
