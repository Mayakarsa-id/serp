package ddg

import (
	"io"
	"fmt"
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
)

func Search(keyword string) ([]serp.SerpItem, error) {
	form := url.Values{}
	form.Add("q", url.QueryEscape(keyword))
	form.Add("s", "10")
	form.Add("kl", "wt-wt")
	req, err := http.NewRequest(http.MethodPost, "https://lite.duckduckgo.com/lite/", strings.NewReader(form.Encode()))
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

	metas := metaRegex.FindAllStringSubmatch(body, -1)
	snippets := snippetRegex.FindAllStringSubmatch(body, -1)
	n := min(len(metas), len(snippets))

	results := make([]serp.SerpItem, n, n)

	for i := 0; i < n; i++ {
		results[i] = serp.SerpItem{
			Url:     metas[i][2],
			Title:   metas[i][3],
			Snippet: strings.TrimSpace(snippets[i][1]),
		}
	}
	return results, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
