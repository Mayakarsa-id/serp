package yahoo

import (
	"io"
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
	var searchUrl = fmt.Sprintf("https://search.yahoo.com/search?%s", form.Encode())

	req, err := http.NewRequest(http.MethodGet, searchUrl, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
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
