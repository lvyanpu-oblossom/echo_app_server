package util

import (
	"bytes"
	"io"
	"net/http"
	"time"
)

const (
	Timeout = 60 * time.Second
)

func HttpPostJson(url string, body []byte) (respBody []byte, code int, err error) {
	return HttpPostJsonWithToken(url, "", body)
}

func HttpGet(url string) (respBody []byte, code int, err error) {
	return HttpGetWithToken(url, "")
}

func HttpGetWithBody(url string, body []byte) (respBody []byte, code int, err error) {
	return httpJsonWithToken("GET", url, "", body)
}

func HttpGetWithQueryParams(url string, params map[string]string) (respBody []byte, code int, err error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, 0, err
	}

	q := req.URL.Query()
	for k, v := range params {
		q.Add(k, v)
	}
	req.URL.RawQuery = q.Encode()
	client := &http.Client{
		Timeout: Timeout,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	respBody, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}
	return respBody, resp.StatusCode, nil
}

func HttpPostJsonWithToken(url, token string, body []byte) (respBody []byte, code int, err error) {
	return httpJsonWithToken("POST", url, token, body)
}

func httpJsonWithToken(method, url, token string, body []byte) (respBody []byte, code int, err error) {
	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{
		Timeout: Timeout,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBody, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	return respBody, resp.StatusCode, nil
}

func HttpGetWithToken(url, token string) (respBody []byte, code int, err error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{
		Timeout: Timeout,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBody, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	return respBody, resp.StatusCode, nil
}

func HttpPatchJsonWithToken(url, token string, body []byte) (respBody []byte, code int, err error) {
	return httpJsonWithToken("PATCH", url, token, body)
}
