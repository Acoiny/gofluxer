package requests

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Does a simple, authorized get request at the given url (adds base url)
// and returns the http response.
func (b *Data) DoGetRequest(url_parts ...string) (*http.Response, error) {
	return b.simpleRequest("GET", nil, url_parts...)
}

func (b *Data) DoPostRequest(body []byte, url_parts ...string) (*http.Response, error) {
	return b.simpleRequest("POST", body, url_parts...)
}

func (b *Data) DoPatchRequest(body []byte, url_parts ...string) (*http.Response, error) {
	return b.simpleRequest("PATCH", body, url_parts...)
}

func (b *Data) DoPutRequest(url_parts ...string) (*http.Response, error) {
	return b.simpleRequest("PUT", nil, url_parts...)
}

func (b *Data) DoDeleteRequest(url_parts ...string) (*http.Response, error) {
	return b.simpleRequest("DELETE", nil, url_parts...)
}

func (b *Data) simpleRequest(method string, body []byte, url_parts ...string) (*http.Response, error) {
	url := strings.Join(url_parts, "/")

	url, _ = strings.CutPrefix(url, "/")

	var buffer io.Reader = nil

	if body != nil {
		buffer = bytes.NewBuffer(body)
	}

	req, err := http.NewRequest(method, fmt.Sprintf("%s/%s", b.BaseURL, url), buffer)
	req.Header.Set("Authorization", "Bot "+b.Token)

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if err != nil {
		return nil, err
	}

	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return nil, err
	}

	return res, err
}
