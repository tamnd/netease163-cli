// Package netease163 is the library behind the netease163 command: the HTTP
// client, JSONP parsing, and typed data models for NetEase 163 news.
//
// The client fetches from the public NetEase JSONP endpoints at
// https://news.163.com. No authentication is required. It sets a real
// User-Agent, paces requests, and retries transient 429/5xx errors with
// exponential backoff.
package netease163

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to NetEase.
const DefaultUserAgent = "netease163/dev (+https://github.com/tamnd/netease163-cli)"

// Config holds constructor parameters for the client.
type Config struct {
	BaseURL        string
	ArticleBaseURL string // base for the 3g.163.com article detail API
	CommentBaseURL string // base for comment.api.163.com
	SearchBaseURL  string // base for so.163.com
	UserAgent      string
	Rate           time.Duration
	Timeout        time.Duration
	Retries        int
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:        "https://news.163.com",
		ArticleBaseURL: "https://3g.163.com",
		CommentBaseURL: "https://comment.api.163.com",
		SearchBaseURL:  "https://so.163.com",
		UserAgent:      DefaultUserAgent,
		Rate:           500 * time.Millisecond,
		Timeout:        30 * time.Second,
		Retries:        3,
	}
}

// Client talks to the NetEase 163 JSONP API.
type Client struct {
	cfg        Config
	httpClient *http.Client
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

// News fetches news articles for the given channel. limit <= 0 means all items.
// channel must be one of: domestic, society, industry, sports, entertainment, tech.
func (c *Client) News(ctx context.Context, channel string, limit int) ([]Article, error) {
	path, ok := channelPaths[channel]
	if !ok {
		return nil, fmt.Errorf("unknown channel %q", channel)
	}
	url := c.cfg.BaseURL + "/special/" + path + "/?callback=data_callback"

	raw, err := c.get(ctx, url)
	if err != nil {
		return nil, err
	}

	items, err := parseJSONP(raw)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", channel, err)
	}

	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}

	out := make([]Article, 0, len(items))
	for i, item := range items {
		out = append(out, wireToArticle(item, i+1))
	}
	return out, nil
}

// Channels returns the list of available channels sorted by name.
func (c *Client) Channels() []ChannelInfo {
	out := make([]ChannelInfo, 0, len(channelPaths))
	for name, path := range channelPaths {
		out = append(out, ChannelInfo{Name: name, Path: path})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// parseJSONP strips the data_callback(...) wrapper and parses the JSON array.
func parseJSONP(body []byte) ([]wireItem, error) {
	body = bytes.TrimPrefix(body, []byte("data_callback("))
	body = bytes.TrimSuffix(bytes.TrimRight(body, "\n\r "), []byte(")"))

	var items []wireItem
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, fmt.Errorf("json unmarshal: %w", err)
	}
	return items, nil
}

// get fetches a URL with pacing and retry logic.
func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.do(ctx, url)
		if err == nil {
			return b, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := readBody(resp)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

// readBody reads up to 8 MB from the response body.
func readBody(resp *http.Response) ([]byte, error) {
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
