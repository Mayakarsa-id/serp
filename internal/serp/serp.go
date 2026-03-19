package serp

import (
	"io"
	"net/http"
)

type SerpItem struct {
	Url	string
	Title	string
	Snippet	string
}

func Request(method, url string, payload io.Reader, headers map[string]string, data *string) error {
	req, err := http.NewRequest(method, url, payload)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Accept", "text/html; charset=utf-8")
	req.Header.Set("Accept-Language", "en-US,en;q=0")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	*data = string(respBytes)
	return nil
}
