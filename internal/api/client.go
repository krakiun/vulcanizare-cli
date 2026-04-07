package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	BaseURL string
	Token   string
	http    *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		BaseURL: baseURL,
		Token:   token,
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

type APIError struct {
	Status  int
	Detail  string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error %d: %s", e.Status, e.Detail)
}

func (c *Client) do(method, path string, body interface{}) (map[string]interface{}, error) {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("eroare conexiune: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if len(respBody) > 0 {
		if err := json.Unmarshal(respBody, &result); err != nil {
			return nil, fmt.Errorf("raspuns invalid de la server")
		}
	}

	if resp.StatusCode >= 400 {
		detail := "eroare necunoscuta"
		if d, ok := result["detail"].(string); ok {
			detail = d
		}
		return nil, &APIError{Status: resp.StatusCode, Detail: detail}
	}

	return result, nil
}

func (c *Client) Post(path string, body interface{}) (map[string]interface{}, error) {
	return c.do("POST", path, body)
}

func (c *Client) Get(path string) (map[string]interface{}, error) {
	return c.do("GET", path, nil)
}
