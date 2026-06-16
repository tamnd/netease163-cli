package netease163

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// Search queries NetEase News via the so.163.com search page and parses the HTML results.
// limit <= 0 returns up to 20 results (one page).
func (c *Client) Search(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("search query must not be empty")
	}

	searchURL := c.cfg.SearchBaseURL + "/search?keyword=" + url.QueryEscape(query) +
		"&type=news&start=0&limit=20"

	raw, err := c.get(ctx, searchURL)
	if err != nil {
		return nil, fmt.Errorf("search %q: %w", query, err)
	}

	results := parseSearchHTML(string(raw))
	if limit > 0 && limit < len(results) {
		results = results[:limit]
	}
	return results, nil
}

// HTML selectors from spec §4.7:
//
//	<ul class="news-list">
//	  <li class="news-item">
//	    <h3 class="news-title"><a href="...">Title</a></h3>
//	    <p class="news-source"><span class="source">Source</span><span class="time">Date</span></p>
//	    <p class="news-abstract">Digest</p>
//	  </li>
//	</ul>
var (
	reSearchItem     = regexp.MustCompile(`(?is)<li[^>]+class="[^"]*news-item[^"]*"[^>]*>(.*?)</li>`)
	reSearchTitle    = regexp.MustCompile(`(?is)<h3[^>]+class="[^"]*news-title[^"]*"[^>]*>.*?<a[^>]+href="([^"]*)"[^>]*>(.*?)</a>`)
	reSearchSource   = regexp.MustCompile(`(?is)<span[^>]+class="[^"]*source[^"]*"[^>]*>(.*?)</span>`)
	reSearchTime     = regexp.MustCompile(`(?is)<span[^>]+class="[^"]*time[^"]*"[^>]*>(.*?)</span>`)
	reSearchAbstract = regexp.MustCompile(`(?is)<p[^>]+class="[^"]*news-abstract[^"]*"[^>]*>(.*?)</p>`)
	reHTMLTag        = regexp.MustCompile(`<[^>]+>`)
)

func parseSearchHTML(body string) []SearchResult {
	items := reSearchItem.FindAllStringSubmatch(body, -1)
	out := make([]SearchResult, 0, len(items))
	for i, m := range items {
		chunk := m[1]

		var title, href, source, date, digest string

		if tm := reSearchTitle.FindStringSubmatch(chunk); tm != nil {
			href = strings.TrimSpace(tm[1])
			title = strings.TrimSpace(reHTMLTag.ReplaceAllString(tm[2], ""))
		}
		if sm := reSearchSource.FindStringSubmatch(chunk); sm != nil {
			source = strings.TrimSpace(reHTMLTag.ReplaceAllString(sm[1], ""))
		}
		if tm := reSearchTime.FindStringSubmatch(chunk); tm != nil {
			date = strings.TrimSpace(reHTMLTag.ReplaceAllString(tm[1], ""))
		}
		if am := reSearchAbstract.FindStringSubmatch(chunk); am != nil {
			digest = strings.TrimSpace(reHTMLTag.ReplaceAllString(am[1], ""))
		}

		if title == "" && href == "" {
			continue
		}

		out = append(out, SearchResult{
			Rank:   i + 1,
			Title:  title,
			Source: source,
			Date:   date,
			Digest: digest,
			URL:    href,
		})
	}
	return out
}
