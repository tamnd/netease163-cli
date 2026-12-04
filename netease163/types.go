package netease163

import (
	"strconv"
	"strings"
	"time"
)

// channelPaths maps friendly channel names to the URL path segment used by NetEase.
var channelPaths = map[string]string{
	"domestic":      "cm_guonei",
	"society":       "cm_shehui",
	"industry":      "cm_yejie",
	"sports":        "cm_sports",
	"entertainment": "cm_fun",
	"tech":          "cm_tec",
	"finance":       "cm_money",
	"auto":          "cm_auto",
	"home":          "cm_house",
	"world":         "cm_guoji",
	"edu":           "cm_edu",
	"game":          "cm_game",
}

// wireItem is the JSON shape returned inside the JSONP array.
type wireItem struct {
	Title       string `json:"title"`
	DocURL      string `json:"docurl"`
	Source      string `json:"source"`
	Time        string `json:"time"`
	Digest      string `json:"digest"`
	ChannelName string `json:"channelname"`
}

// Article is the record emitted for the news command.
type Article struct {
	Rank    int    `json:"rank"`
	Title   string `json:"title"`
	Source  string `json:"source"`
	Channel string `json:"channel"`
	Digest  string `json:"digest"`
	Date    string `json:"date"`
	URL     string `json:"url"`
}

// ChannelInfo describes one available news channel.
type ChannelInfo struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// wireToArticle converts a wireItem to an Article.
func wireToArticle(item wireItem, rank int) Article {
	date := item.Time
	if ts, err := strconv.ParseInt(item.Time, 10, 64); err == nil {
		date = time.Unix(ts, 0).UTC().Format("2006-01-02")
	}
	return Article{
		Rank:    rank,
		Title:   item.Title,
		Source:  item.Source,
		Channel: item.ChannelName,
		Digest:  item.Digest,
		Date:    date,
		URL:     item.DocURL,
	}
}

// ArticleDetail is a fully fetched article with body content.
type ArticleDetail struct {
	DocID        string   `json:"docid"`
	Title        string   `json:"title"`
	URL          string   `json:"url"`
	Source       string   `json:"source"`
	Editor       string   `json:"editor"`
	PublishedAt  string   `json:"published_at"`
	Digest       string   `json:"digest"`
	Body         string   `json:"body"`
	Keywords     []string `json:"keywords"`
	Tags         []string `json:"tags"`
	CommentCount int      `json:"comment_count"`
}

// Comment is a single reader comment on an article.
type Comment struct {
	CommentID  string `json:"comment_id"`
	Content    string `json:"content"`
	Likes      int    `json:"likes"`
	Replies    int    `json:"replies"`
	CreatedAt  string `json:"created_at"`
	Nickname   string `json:"nickname"`
	TotalCount int    `json:"total_count,omitempty"`
}

// SearchResult is one hit from a NetEase search query.
type SearchResult struct {
	Rank    int    `json:"rank"`
	Title   string `json:"title"`
	Source  string `json:"source"`
	Date    string `json:"date"`
	Digest  string `json:"digest"`
	URL     string `json:"url"`
}

// extractDocID derives the 16-char article docid from a 163.com article URL.
// e.g. "https://www.163.com/dy/article/KVACHDNB0514D3UH.html" -> "KVACHDNB0514D3UH"
func extractDocID(docurl string) string {
	parts := strings.Split(docurl, "/")
	last := parts[len(parts)-1]
	return strings.TrimSuffix(last, ".html")
}

// unixToRFC3339 converts a Unix-seconds string to RFC3339 UTC.
func unixToRFC3339(s string) string {
	ts, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return s
	}
	return time.Unix(ts, 0).UTC().Format(time.RFC3339)
}

// unixMilliToRFC3339 converts a Unix-milliseconds int64 to RFC3339 UTC.
func unixMilliToRFC3339(ms int64) string {
	return time.UnixMilli(ms).UTC().Format(time.RFC3339)
}
