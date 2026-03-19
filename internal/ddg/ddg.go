package ddg

import (
	"github.com/Mayakarsa-id/serp/internal/serp"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

var ddgLink = regexp.MustCompile(`"(https:\/\/links\.duckduckgo\.com\/d\.js[^">]+)">`)

var (
	nextParamsPattern string         = `<input type="hidden" name="nextParams" value="([^"]*?)"`
	nextParamsRegex   *regexp.Regexp = regexp.MustCompile(nextParamsPattern)
	vRegex            *regexp.Regexp = regexp.MustCompile(`<input type="hidden" name="v" value="([^"]+)"`)
	oRegex            *regexp.Regexp = regexp.MustCompile(`<input type="hidden" name="o" value="([^"]+)"`)
	dcRegex           *regexp.Regexp = regexp.MustCompile(`<input type="hidden" name="dc" value="([^"]+)"`)
	apiRegex          *regexp.Regexp = regexp.MustCompile(`<input type="hidden" name="api" value="([^"]+)"`)
	vqdRegex          *regexp.Regexp = regexp.MustCompile(`<input type="hidden" name="vqd" value="([^"]+)"`)
	metaRegex         *regexp.Regexp = regexp.MustCompile(`<tr>\s*?<td valign="top">(\s*|[^<]*)?<\/td>\s*?<td>\s*?<a .*?href="([^"]+)".*?>(.*?)<\/a>`)
	snippetRegex      *regexp.Regexp = regexp.MustCompile(`<td class='result-snippet'>\s*?(.*?)\s*?<\/td>`)

	b1Regex *regexp.Regexp = regexp.MustCompile(`<(\/?b)>`)
	b2Regex *regexp.Regexp = regexp.MustCompile(`\\u003c(\/?b)>`)
)

func Search(keyword, offset string) (serp.SerpResponse, error) {
	form := url.Values{}
	form.Add("q", keyword)
	form.Add("s", "10")
	form.Add("kl", "wt-wt")

	if len(offset) > 0 {
		query, err := url.QueryUnescape(offset)
		if err != nil {
			return serp.SerpResponse{}, err
		}

		values, err := url.ParseQuery(query)
		if err != nil {
			return serp.SerpResponse{}, err
		}

		for k, v := range values {
			form.Add(k, v[0])
		}
	}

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
		return serp.SerpResponse{}, err
	}

	metas := metaRegex.FindAllStringSubmatch(body, -1)
	snippets := snippetRegex.FindAllStringSubmatch(body, -1)
	hasNext, _ := regexp.MatchString(nextParamsPattern, body)
	n := serp.Min([]int{len(metas), len(snippets)})

	items := make([]serp.SerpItem, n, n)

	for i := 0; i < n; i++ {
		items[i] = serp.SerpItem{
			Url:     metas[i][2],
			Title:   metas[i][3],
			Snippet: serp.CleanSnippet(snippets[i][1], b1Regex, b2Regex),
		}
	}

	next := url.Values{}
	if hasNext {
		nextParams := nextParamsRegex.FindStringSubmatch(body)
		v := vRegex.FindStringSubmatch(body)
		o := oRegex.FindStringSubmatch(body)
		dc := dcRegex.FindStringSubmatch(body)
		api := apiRegex.FindStringSubmatch(body)
		vqd := vqdRegex.FindStringSubmatch(body)
		next.Add("nextParams", nextParams[1])
		next.Add("v", v[1])
		next.Add("o", o[1])
		next.Add("dc", dc[1])
		next.Add("api", api[1])
		next.Add("vqd", vqd[1])
	}

	result := serp.SerpResponse{
		Items:   items,
		HasNext: hasNext,
		Next:    url.QueryEscape(next.Encode()),
	}

	return result, nil
}
