package yahoo

import (
	"net/http"
	"net/url"
	"regexp"
	"strconv"

	"github.com/Mayakarsa-id/serp/internal/serp"
)

var (
	urlRegex     = regexp.MustCompile(`<div class="compTitle options-toggle"><a class="[^"]+" .*?href=".*?RU=([^\/]+)\/[^"]+"[^>]*?>`)
	titleRegex   = regexp.MustCompile(`<h3 style="display:block" class="title [^"]+"><span [^>]*?>(.*?)<\/span><\/h3>`)
	snippetRegex = regexp.MustCompile(`<div class="compText[^"]+"><p class="[^"]+">(.*?)<\/p><\/div>`)

	nextRegex = regexp.MustCompile(`<a class="next" [^>]*?>Next</a>`)

	b1Regex = regexp.MustCompile(`<(\/?b)>`)
	b2Regex = regexp.MustCompile(`\\u003c(\/?b)>`)
)

func buildURL(keyword string, offset int8) string {
	form := url.Values{}
	form.Add("p", keyword)
	form.Add("b", strconv.Itoa(int(offset)*7+1))
	form.Add("pz", "7")
	form.Add("bct", "0")
	form.Add("xargs", "0")

	return "https://search.yahoo.com/search?" + form.Encode()
}

func safeExtract(match []string, idx int) string {
	if len(match) > idx {
		return match[idx]
	}
	return ""
}

func parseItems(body string) []serp.SerpItem {
	urls := urlRegex.FindAllStringSubmatch(body, -1)
	titles := titleRegex.FindAllStringSubmatch(body, -1)
	snippets := snippetRegex.FindAllStringSubmatch(body, -1)

	n := serp.Min([]int{len(urls), len(titles), len(snippets)})
	items := make([]serp.SerpItem, n)

	for i := 0; i < n; i++ {
		rawURL := safeExtract(urls[i], 1)
		decodedURL, _ := url.PathUnescape(rawURL)

		items[i] = serp.SerpItem{
			Url:   decodedURL,
			Title: safeExtract(titles[i], 1),
			Snippet: serp.CleanSnippet(
				safeExtract(snippets[i], 1),
				b1Regex,
				b2Regex,
			),
		}
	}

	return items
}

func buildNext(body string, offset int8) (bool, string) {
	if !nextRegex.MatchString(body) {
		return false, ""
	}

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
	hasNext, next := buildNext(body, offset)

	return serp.SerpResponse{
		Items:   items,
		HasNext: hasNext,
		Next:    next,
	}, nil
}
