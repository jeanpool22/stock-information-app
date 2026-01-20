package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

const (
	DefaultTimeout       = 30 * time.Second
	MaxIdleConns         = 100
	MaxIdleConnsPerHost  = 10
	IdleConnTimeout      = 90 * time.Second
	MaxRetries           = 3
	PageFetchDelay       = 100 * time.Millisecond
	ServerErrorThreshold = 500
	ClientErrorMin       = 400
	ClientErrorMax       = 500
)

type StockFetcher interface {
	FetchStocks(ctx context.Context, cursor string) (*ExternalAPIResponse, error)
	FetchAllStocks(ctx context.Context) ([]ExternalStock, error)
	Close()
}

type Config struct {
	BaseURL string
	APIKey  string
	Timeout time.Duration
}

type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

func NewClient(cfg Config) *Client {
	if cfg.Timeout == 0 {
		cfg.Timeout = DefaultTimeout
	}

	return &Client{
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
			Transport: &http.Transport{
				MaxIdleConns:        MaxIdleConns,
				MaxIdleConnsPerHost: MaxIdleConnsPerHost,
				IdleConnTimeout:     IdleConnTimeout,
			},
		},
		baseURL: cfg.BaseURL,
		apiKey:  cfg.APIKey,
	}
}

func (c *Client) FetchStocks(ctx context.Context, cursor string) (*ExternalAPIResponse, error) {
	url := c.buildURL(cursor)
	var lastErr error

	for attempt := 1; attempt <= MaxRetries; attempt++ {
		response, err := c.executeRequest(ctx, url, attempt)
		if err == nil {
			log.Printf("Successfully fetched %d stocks (next_page: %s, next: %s)",
				len(response.Items), cursor, response.NextPage)
			return response, nil
		}

		if !isRetryableError(err) {
			return nil, err
		}

		lastErr = err
		if attempt < MaxRetries {
			c.waitWithBackoff(attempt)
		}
	}

	return nil, lastErr
}

func (c *Client) buildURL(cursor string) string {
	if cursor != "" {
		return fmt.Sprintf("%s?next_page=%s", c.baseURL, cursor)
	}
	return c.baseURL
}

func (c *Client) createRequest(ctx context.Context, url string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	return req, nil
}

func (c *Client) executeRequest(ctx context.Context, url string, attempt int) (*ExternalAPIResponse, error) {
	req, err := c.createRequest(ctx, url)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &retryableError{
			err: fmt.Errorf("request failed (attempt %d/%d): %w", attempt, MaxRetries, err),
		}
	}
	defer resp.Body.Close()

	return c.handleResponse(resp, attempt)
}

func (c *Client) handleResponse(resp *http.Response, attempt int) (*ExternalAPIResponse, error) {
	if resp.StatusCode >= ServerErrorThreshold {
		bodyBytes, _ := io.ReadAll(resp.Body)
		if len(bodyBytes) > 0 {
			log.Printf("Server error response: %s", string(bodyBytes))
		}
		return nil, &retryableError{
			err: fmt.Errorf("server error: status %d (attempt %d/%d)", resp.StatusCode, attempt, MaxRetries),
		}
	}

	if resp.StatusCode >= ClientErrorMin && resp.StatusCode < ClientErrorMax {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("client error: status %d (failed to read body: %w)", resp.StatusCode, err)
		}
		return nil, fmt.Errorf("client error: status %d - %s", resp.StatusCode, string(bodyBytes))
	}

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return c.parseResponse(resp)
}

func (c *Client) parseResponse(resp *http.Response) (*ExternalAPIResponse, error) {
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var apiResponse ExternalAPIResponse
	if err := json.Unmarshal(bodyBytes, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}
	return &apiResponse, nil
}

func (c *Client) waitWithBackoff(attempt int) {
	backoffDuration := time.Duration(attempt*attempt) * time.Second
	log.Printf("Retrying in %v... (attempt %d/%d)", backoffDuration, attempt, MaxRetries)
	time.Sleep(backoffDuration)
}

type retryableError struct {
	err error
}

func (e *retryableError) Error() string {
	return e.err.Error()
}

func isRetryableError(err error) bool {
	_, ok := err.(*retryableError)
	return ok
}

func (c *Client) FetchAllStocks(ctx context.Context) ([]ExternalStock, error) {
	var allStocks []ExternalStock
	cursor := ""
	pageCount := 0

	log.Printf("Starting to fetch all stocks from API...")

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("context canceled while fetching stocks: %w", ctx.Err())
		default:
		}

		pageCount++
		log.Printf("Fetching page %d (next_page: %s)...", pageCount, cursor)

		response, err := c.FetchStocks(ctx, cursor)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch page %d: %w", pageCount, err)
		}

		allStocks = append(allStocks, response.Items...)
		log.Printf("Page %d: fetched %d stocks (total: %d)", pageCount, len(response.Items), len(allStocks))

		if response.NextPage == "" {
			log.Printf("Reached last page. Total stocks fetched: %d from %d pages", len(allStocks), pageCount)
			break
		}

		cursor = response.NextPage
		time.Sleep(PageFetchDelay)
	}

	return allStocks, nil
}

func (c *Client) Close() {
	if transport, ok := c.httpClient.Transport.(*http.Transport); ok {
		transport.CloseIdleConnections()
	}
}
