package serp

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type SerpItem struct {
	Url     string
	Title   string
	Snippet string
}

type SerpResponse struct {
	Engine  string
	Keyword string
	Items   []SerpItem
	HasNext bool
	Next    string
	Offset  string
	Ref     string
}

var (
	tagRegex *regexp.Regexp = regexp.MustCompile(`<\/?[^>]*?>`)
	client   *http.Client   = &http.Client{
		Timeout: 15 * time.Second,
	}
)

func Min(a []int) int {
	var min int
	for i := 0; i < len(a); i++ {
		if i == 0 {
			min = a[i]
			continue
		}
		if a[i] < min {
			min = a[i]
		}
	}
	return min
}

func CleanSnippet(s string, strong1, strong2 *regexp.Regexp) string {
	s = string(strong1.ReplaceAll([]byte(s), []byte(`\u003c$1>`)))
	s = string(tagRegex.ReplaceAll([]byte(s), []byte("")))
	s = string(strong2.ReplaceAll([]byte(s), []byte("<$1>")))
	return strings.TrimSpace(s)
}

func Request(method, url string, payload io.Reader, headers map[string]string) (string, error) {
	req, err := http.NewRequest(method, url, payload)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Accept", "text/html; charset=utf-8")
	req.Header.Set("Accept-Language", "en-US,en;q=0")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(respBytes), nil
}
