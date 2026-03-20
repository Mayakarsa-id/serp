package ddg

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/Mayakarsa-id/serp/internal/serp"
)

var (
	nextParamsRegex = regexp.MustCompile(`<input type="hidden" name="nextParams" value="([^"]*?)"`)
	sRegex          = regexp.MustCompile(`<input type="hidden" name="s" value="([^"]+)"`)
	vRegex          = regexp.MustCompile(`<input type="hidden" name="v" value="([^"]+)"`)
	oRegex          = regexp.MustCompile(`<input type="hidden" name="o" value="([^"]+)"`)
	dcRegex         = regexp.MustCompile(`<input type="hidden" name="dc" value="([^"]+)"`)
	apiRegex        = regexp.MustCompile(`<input type="hidden" name="api" value="([^"]+)"`)
	vqdRegex        = regexp.MustCompile(`<input type="hidden" name="vqd" value="([^"]+)"`)

	metaRegex    = regexp.MustCompile(`<tr>\s*?<td valign="top">(\s*|[^<]*)?<\/td>\s*?<td>\s*?<a .*?href="([^"]+)".*?>(.*?)<\/a>`)
	snippetRegex = regexp.MustCompile(`<td class='result-snippet'>\s*?(.*?)\s*?<\/td>`)

	b1Regex = regexp.MustCompile(`<(\/?b)>`)
	b2Regex = regexp.MustCompile(`\\u003c(\/?b)>`)
)

func extract(regex *regexp.Regexp, body string) string {
	match := regex.FindAllStringSubmatch(body, -1)
	if len(match) > 1 {
		return match[len(match)-1][1]
	}
	return ""
}

func buildForm(keyword, offset string) (url.Values, error) {
	form := url.Values{}
	form.Add("q", keyword)
	form.Add("kl", "wt-wt")

	if offset == "" {
		return form, nil
	}

	query, err := url.QueryUnescape(offset)
	if err != nil {
		return nil, err
	}

	values, err := url.ParseQuery(query)
	if err != nil {
		return nil, err
	}

	for k, v := range values {
		if len(v) > 0 {
			form.Add(k, v[0])
		}
	}

	return form, nil
}

func parseItems(body string) []serp.SerpItem {
	metas := metaRegex.FindAllStringSubmatch(body, -1)
	snippets := snippetRegex.FindAllStringSubmatch(body, -1)

	n := serp.Min([]int{len(metas), len(snippets)})
	items := make([]serp.SerpItem, n)

	for i := 0; i < n; i++ {
		items[i] = serp.SerpItem{
			Url:     metas[i][2],
			Title:   metas[i][3],
			Snippet: serp.CleanSnippet(snippets[i][1], b1Regex, b2Regex),
		}
	}

	return items
}

func buildNext(body string) (bool, string) {
	if !nextParamsRegex.MatchString(body) {
		return false, ""
	}

	next := url.Values{}
	next.Add("nextParams", extract(nextParamsRegex, body))
	next.Add("s", extract(sRegex, body))
	next.Add("v", extract(vRegex, body))
	next.Add("o", extract(oRegex, body))
	next.Add("dc", extract(dcRegex, body))
	next.Add("api", extract(apiRegex, body))
	next.Add("vqd", extract(vqdRegex, body))

	return true, url.QueryEscape(next.Encode())
}

func Search(data *serp.SerpResponse, keyword, offset string) error {
	form, err := buildForm(keyword, offset)
	if err != nil {
		return err
	}

	body, err := serp.Request(
		http.MethodPost,
		"https://lite.duckduckgo.com/lite/",
		strings.NewReader(form.Encode()),
		map[string]string{
			"Content-Type": "application/x-www-form-urlencoded",
		},
	)
	if err != nil {
		return err
	}

	items := parseItems(body)
	hasNext, next := buildNext(body)

	data.Items =   items;
		data.HasNext = hasNext;
		data.Next =    next;
	return nil
}
