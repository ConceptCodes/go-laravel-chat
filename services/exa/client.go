package exa

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	searchURL        = "https://api.exa.ai/search"
	resultLimit      = 5
	maxQueryBytes    = 4096
	maxResponseBytes = 1 << 20
)

type Client struct {
	apiKey string
	http   *http.Client
}

type Result struct {
	Title         string   `json:"title"`
	URL           string   `json:"url"`
	PublishedDate string   `json:"publishedDate,omitempty"`
	Highlights    []string `json:"highlights,omitempty"`
}

type searchRequest struct {
	Query      string         `json:"query"`
	Type       string         `json:"type"`
	NumResults int            `json:"numResults"`
	Contents   searchContents `json:"contents"`
}

type searchContents struct {
	Highlights bool `json:"highlights"`
}

func New(apiKey string) *Client {
	return &Client{
		apiKey: strings.TrimSpace(apiKey),
		http: &http.Client{
			Timeout: 20 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *Client) Search(ctx context.Context, query string) ([]Result, error) {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > maxQueryBytes {
		return nil, fmt.Errorf("exa: query must be between 1 and %d bytes", maxQueryBytes)
	}
	if c.apiKey == "" {
		return nil, errors.New("exa: EXA_API_KEY is not configured")
	}

	body, err := json.Marshal(searchRequest{
		Query:      query,
		Type:       "auto",
		NumResults: resultLimit,
		Contents:   searchContents{Highlights: true},
	})
	if err != nil {
		return nil, fmt.Errorf("exa: encode search request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, searchURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("exa: build search request: %w", err)
	}
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("exa: send search request: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("exa: search returned HTTP %d", res.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("exa: read search response: %w", err)
	}
	if len(data) > maxResponseBytes {
		return nil, errors.New("exa: search response exceeds size limit")
	}

	var response struct {
		Results *[]Result `json:"results"`
	}
	if err := json.Unmarshal(data, &response); err != nil || response.Results == nil {
		return nil, errors.New("exa: invalid search response")
	}

	results := make([]Result, 0, resultLimit)
	for _, result := range *response.Results {
		source, err := url.Parse(result.URL)
		if err != nil || source.Hostname() == "" || source.User != nil ||
			(source.Scheme != "https" && source.Scheme != "http") {
			continue
		}
		results = append(results, result)
		if len(results) == resultLimit {
			break
		}
	}
	return results, nil
}
