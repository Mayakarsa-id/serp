package yahoo

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"

	"github.com/Mayakarsa-id/serp/internal/serp"
)

var (
	urlRegex     *regexp.Regexp = regexp.MustCompile(`<div class="compTitle options-toggle"><a class="[^"]+" .*?href=".*?RU=([^\/]+)\/[^"]+"[^>]*?>`)
	titleRegex   *regexp.Regexp = regexp.MustCompile(`<h3 style="display:block" class="title [^"]+"><span [^>]*?>(.*?)<\/span><\/h3>`)
	snippetRegex *regexp.Regexp = regexp.MustCompile(`<div class="compText[^"]+"><p class="[^"]+">(.*?)<\/p><\/div>`)

	b1Regex *regexp.Regexp = regexp.MustCompile(`<(\/?b)>`)
	b2Regex *regexp.Regexp = regexp.MustCompile(`\\u003c(\/?b)>`)
)

func Search(keyword string, offset int8) (serp.SerpResponse, error) {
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
		return serp.SerpResponse{}, err
	}

	urls := urlRegex.FindAllStringSubmatch(body, -1)
	titles := titleRegex.FindAllStringSubmatch(body, -1)
	snippets := snippetRegex.FindAllStringSubmatch(body, -1)
	hasNext, _ := regexp.MatchString(`<a class="next" [^>]*?>Next</a>`, body)

	n := serp.Min([]int{len(urls), len(titles), len(snippets)})
	items := make([]serp.SerpItem, n)

	for i := 0; i < n; i++ {
		url, _ := url.PathUnescape(urls[i][1])
		items[i] = serp.SerpItem{
			Url:     url,
			Title:   titles[i][1],
			Snippet: serp.CleanSnippet(snippets[i][1], b1Regex, b2Regex),
		}
	}

	var next string
	if hasNext {
		next = fmt.Sprintf("%d", offset+1)
	}

	result := serp.SerpResponse{
		Items:   items,
		HasNext: hasNext,
		Next:    next,
	}

	return result, nil
}
