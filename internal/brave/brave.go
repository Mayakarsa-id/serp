package brave

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"

	"github.com/Mayakarsa-id/serp/internal/serp"
)

var (
	urlRegex     *regexp.Regexp = regexp.MustCompile(`<div class="result-content [^"]+"><a href="([^"]+)" target="_self"[^>]*?>`)
	titleRegex   *regexp.Regexp = regexp.MustCompile(`<div class="title search-snippet-title [^"]+" title="([^"]+)">.*?<\/div>`)
	snippetRegex *regexp.Regexp = regexp.MustCompile(`<div class="generic-snippet[^"]+"><div class="content [^"]+">(.*?)<\/div>`)

	strong1Regex *regexp.Regexp = regexp.MustCompile(`<(\/?strong)>`)
	strong2Regex *regexp.Regexp = regexp.MustCompile(`\\u003c(\/?strong)>`)
	tagRegex     *regexp.Regexp = regexp.MustCompile(`<\/?[^>]*?>`)
)

func Search(keyword string, offset int) ([]serp.SerpItem, error) {
	var searchURL string = fmt.Sprintf(
		"https://search.brave.com/search?q=%s&source=web&offset=%d",
		url.QueryEscape(keyword),
		offset,
	)

	req, err := http.NewRequest(http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	body := string(bodyBytes)

	urls := urlRegex.FindAllStringSubmatch(body, -1)
	titles := titleRegex.FindAllStringSubmatch(body, -1)
	snippets := snippetRegex.FindAllStringSubmatch(body, -1)

	n := min(len(urls), len(titles), len(snippets))

	results := make([]serp.SerpItem, 0, n)

	for i := 0; i < n; i++ {
		results = append(results, serp.SerpItem{
			Url:     urls[i][1],
			Title:   titles[i][1],
			Snippet: cleanSnippet(snippets[i][1]),
		})
	}

	return results, nil
}

func cleanSnippet(s string) string {
	s = string(strong1Regex.ReplaceAll([]byte(s), []byte(`\u003c$1>`)))
	s = string(tagRegex.ReplaceAll([]byte(s), []byte("")))
	s = string(strong2Regex.ReplaceAll([]byte(s), []byte("<$1>")))

	return s
}

func min(a, b, c int) int {
	if a < b && a < c {
		return a
	}
	if b < c {
		return b
	}
	return c
}
