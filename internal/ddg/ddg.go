package ddg

import (
	"strings"
	"regexp"
	"net/url"
	"net/http"
	"github.com/Mayakarsa-id/serp/internal/serp"
)

var ddgLink = regexp.MustCompile(`"(https:\/\/links\.duckduckgo\.com\/d\.js[^">]+)">`);

var (
	nextParamsRegex	*regexp.Regexp = regexp.MustCompile(`input type="hidden" name="nextParams" value="([^"]+)"`);
	vRegex			*regexp.Regexp = regexp.MustCompile(`input type="hidden" name="v" value="([^"]+)"`);
	oRegex			*regexp.Regexp = regexp.MustCompile(`input type="hidden" name="o" value="([^"]+)"`);
	dcRegex			*regexp.Regexp = regexp.MustCompile(`input type="hidden" name="dc" value="([^"]+)"`);
	apiRegex		*regexp.Regexp = regexp.MustCompile(`input type="hidden" name="api" value="([^"]+)"`);
	vqdRegex		*regexp.Regexp = regexp.MustCompile(`input type="hidden" name="vqd" value="([^"]+)"`);
	metaRegex		*regexp.Regexp = regexp.MustCompile(`<tr>\s*?<td valign="top">(\s*|[^<]*)?<\/td>\s*?<td>\s*?<a .*?href="([^"]+)".*?>(.*?)<\/a>`);
	snippetRegex	*regexp.Regexp = regexp.MustCompile(`<td class='result-snippet'>\s*?(.*?)\s*?<\/td>`);

	b1Regex *regexp.Regexp 		= regexp.MustCompile(`<(\/?b)>`)
	b2Regex *regexp.Regexp 		= regexp.MustCompile(`\\u003c(\/?b)>`)
)

func Search(keyword string) ([]serp.SerpItem, error) {
	form := url.Values{}
	form.Add("q", keyword)
	form.Add("s", "10")
	form.Add("kl", "wt-wt")

	var body string
	err := serp.Request(
		http.MethodPost,
		"https://lite.duckduckgo.com/lite/",
		strings.NewReader(form.Encode()),
		map[string]string{
			"Content-Type": "application/x-www-form-urlencoded",
		},
		&body,
	)
	if err != nil {
		return nil, err
	}

	metas := metaRegex.FindAllStringSubmatch(body, -1)
	snippets := snippetRegex.FindAllStringSubmatch(body, -1)
	n := serp.Min([]int{len(metas), len(snippets)})

	results := make([]serp.SerpItem, n, n)

	for i := 0; i < n; i++ {
		results[i] = serp.SerpItem{
			Url:     metas[i][2],
			Title:   metas[i][3],
			Snippet: serp.CleanSnippet(snippets[i][1], b1Regex, b2Regex),
		}
	}
	return results, nil
}
