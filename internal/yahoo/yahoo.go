package yahoo

import (
	"fmt"
	"regexp"
	"strings"
	"net/url"
	"net/http"

	"github.com/Mayakarsa-id/serp/internal/serp"
)

var (
	urlRegex *regexp.Regexp	 	= regexp.MustCompile(`<div class="compTitle options-toggle"><a class="[^"]+" .*?href=".*?RU=([^\/]+)\/[^"]+"[^>]*?>`);
	titleRegex *regexp.Regexp 	= regexp.MustCompile(`<h3 style="display:block" class="title [^"]+"><span [^>]*?>(.*?)<\/span><\/h3>`);
	snippetRegex *regexp.Regexp = regexp.MustCompile(`<div class="compText[^"]+"><p class="[^"]+">(.*?)<\/p><\/div>`);

	b1Regex *regexp.Regexp 		= regexp.MustCompile(`<(\/?b)>`)
	b2Regex *regexp.Regexp 		= regexp.MustCompile(`\\u003c(\/?b)>`)
	tagRegex     *regexp.Regexp = regexp.MustCompile(`<\/?[^>]*?>`)
)

func Search(keyword string, offset int8) ([]serp.SerpItem, error) {
	form := url.Values{}
	form.Add("p", keyword)
	form.Add("b", fmt.Sprintf("%d", offset*7+1))
	form.Add("pz", "7")
	form.Add("bct", "0")
	form.Add("xargs", "0")
	var searchUrl = "https://search.yahoo.com/search?" + form.Encode()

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

	n := min(len(urls), len(titles), len(snippets))

	results := make([]serp.SerpItem, n)

	for i := 0; i < n; i++ {
		url, err := url.PathUnescape(urls[i][1])
		if err != nil {
			break
		}
		results[i] = serp.SerpItem{
			Url:	url,
			Title:   titles[i][1],
			Snippet: strings.TrimSpace(cleanSnippet(snippets[i][1])),
		}
	}

	return results, nil
}

func cleanSnippet(s string) string {
	s = string(b1Regex.ReplaceAll([]byte(s), []byte(`\u003c$1>`)))
	s = string(tagRegex.ReplaceAll([]byte(s), []byte("")))
	s = string(b2Regex.ReplaceAll([]byte(s), []byte("<$1>")))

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
