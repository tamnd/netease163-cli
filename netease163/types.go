package netease163

import (
	"strconv"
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
