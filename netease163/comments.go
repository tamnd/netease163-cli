package netease163

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// productID is the fixed NetEase News product identifier for the comment API.
const productID = "a2869674571f77b5a0867c3d71db5856"

// Comments fetches the top (hot) comments for the article identified by docid or URL.
// limit <= 0 uses the API default (up to 7 hot comments).
func (c *Client) Comments(ctx context.Context, docidOrURL string, limit int) ([]Comment, error) {
	docid := docidOrURL
	if strings.Contains(docidOrURL, "/") {
		docid = extractDocID(docidOrURL)
	}
	if docid == "" {
		return nil, fmt.Errorf("cannot extract docid from %q", docidOrURL)
	}

	url := c.cfg.CommentBaseURL + "/api/v1/products/" + productID +
		"/threads/" + docid + "/hotComments"

	raw, err := c.getWithReferer(ctx, url, "https://news.163.com/")
	if err != nil {
		return nil, err
	}

	var resp wireCommentsResp
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("parse comments %s: %w", docid, err)
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("comments %s: server returned code %d", docid, resp.Code)
	}

	hot := resp.Data.HotComments
	if limit > 0 && limit < len(hot) {
		hot = hot[:limit]
	}

	out := make([]Comment, 0, len(hot))
	for _, wc := range hot {
		c := Comment{
			CommentID:  wc.CommentID,
			Content:    wc.Content,
			Likes:      wc.Likes,
			Replies:    wc.Replys,
			CreatedAt:  unixMilliToRFC3339(wc.CreateTime),
			Nickname:   wc.UserInfo.Nickname,
			TotalCount: resp.Data.TotalCount,
		}
		out = append(out, c)
	}
	return out, nil
}

// wire types for comment API.
type wireCommentsResp struct {
	Code int              `json:"code"`
	Data wireCommentsData `json:"data"`
}

type wireCommentsData struct {
	HotComments []wireComment `json:"hotComments"`
	TotalCount  int           `json:"totalCount"`
}

type wireComment struct {
	CommentID  string       `json:"commentId"`
	Content    string       `json:"content"`
	Likes      int          `json:"likes"`
	Replys     int          `json:"replys"`
	CreateTime int64        `json:"createTime"`
	UserInfo   wireUserInfo `json:"userInfo"`
}

type wireUserInfo struct {
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// getWithReferer fetches a URL with a Referer header, using retry/pacing.
func (c *Client) getWithReferer(ctx context.Context, url, referer string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.doWithReferer(ctx, url, referer)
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

func (c *Client) doWithReferer(ctx context.Context, url, referer string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Referer", referer)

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
