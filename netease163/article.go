package netease163

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Article fetches the full detail for a single article identified by docid or URL.
// If the argument looks like a URL, the docid is extracted from it.
func (c *Client) Article(ctx context.Context, docidOrURL string) (ArticleDetail, error) {
	docid := docidOrURL
	if strings.Contains(docidOrURL, "/") {
		docid = extractDocID(docidOrURL)
	}
	if docid == "" {
		return ArticleDetail{}, fmt.Errorf("cannot extract docid from %q", docidOrURL)
	}

	url := c.cfg.ArticleBaseURL + "/touch/reconstruct/article/info/" + docid + ".json"
	raw, err := c.get(ctx, url)
	if err != nil {
		return ArticleDetail{}, err
	}

	var resp wireArticleResp
	if err := json.Unmarshal(raw, &resp); err != nil {
		return ArticleDetail{}, fmt.Errorf("parse article %s: %w", docid, err)
	}
	if resp.Code != 200 {
		return ArticleDetail{}, fmt.Errorf("article %s: server returned code %d", docid, resp.Code)
	}

	d := resp.Data
	tags := make([]string, 0, len(d.Tags))
	for _, t := range d.Tags {
		if t.Name != "" {
			tags = append(tags, t.Name)
		}
	}

	return ArticleDetail{
		DocID:        docid,
		Title:        d.Title,
		URL:          "https://www.163.com/dy/article/" + docid + ".html",
		Source:       d.Source,
		Editor:       d.Editor,
		PublishedAt:  unixToRFC3339(d.PTime),
		Digest:       d.Digest,
		Body:         stripHTML(d.Body),
		Keywords:     d.Keywords,
		Tags:         tags,
		CommentCount: d.ReplyCount,
	}, nil
}

// wire types for article detail API.
type wireArticleResp struct {
	Code int             `json:"code"`
	Data wireArticleData `json:"data"`
}

type wireArticleData struct {
	Title      string        `json:"title"`
	Source     string        `json:"source"`
	Editor     string        `json:"editor"`
	Body       string        `json:"body"`
	Keywords   []string      `json:"keywords"`
	Tags       []wireTag     `json:"tags"`
	ReplyCount int           `json:"replyCount"`
	PTime      string        `json:"ptime"`
	Digest     string        `json:"digest"`
}

type wireTag struct {
	Name string `json:"name"`
}

// stripHTML removes script/style blocks and HTML tags, converting <p>/<br> to newlines.
var (
	reScript = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	reStyle  = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	rePBR    = regexp.MustCompile(`(?i)</?(?:p|br)\s*/?>`)
	reTag    = regexp.MustCompile(`<[^>]+>`)
	reSpace  = regexp.MustCompile(`[ \t]+`)
	reLines  = regexp.MustCompile(`\n{3,}`)
)

func stripHTML(s string) string {
	s = reScript.ReplaceAllString(s, "")
	s = reStyle.ReplaceAllString(s, "")
	s = rePBR.ReplaceAllString(s, "\n")
	s = reTag.ReplaceAllString(s, "")
	s = reSpace.ReplaceAllString(s, " ")
	s = reLines.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}
