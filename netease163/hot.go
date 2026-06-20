package netease163

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

// Hot fetches today's hot/trending articles from NetEase News.
// limit <= 0 means all items.
func (c *Client) Hot(ctx context.Context, limit int) ([]Article, error) {
	url := c.cfg.BaseURL + "/special/0001386F/news_hot.js"
	raw, err := c.get(ctx, url)
	if err != nil {
		return nil, err
	}

	items, err := parseVarData(raw)
	if err != nil {
		return nil, fmt.Errorf("parse hot feed: %w", err)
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

// parseVarData strips the "var data=...;" JS variable wrapper and parses the JSON array.
func parseVarData(body []byte) ([]wireItem, error) {
	body = bytes.TrimSpace(body)
	body = bytes.TrimPrefix(body, []byte("var data="))
	body = bytes.TrimSuffix(body, []byte(";"))
	body = bytes.TrimSpace(body)

	var items []wireItem
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, fmt.Errorf("json unmarshal: %w", err)
	}
	return items, nil
}
