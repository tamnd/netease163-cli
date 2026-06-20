package netease163_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/netease163-cli/netease163"
)

func newArticleTestClient(ts *httptest.Server) *netease163.Client {
	cfg := netease163.DefaultConfig()
	cfg.ArticleBaseURL = ts.URL
	cfg.Rate = 0
	return netease163.NewClient(cfg)
}

func TestArticleParseResponse(t *testing.T) {
	payload := map[string]any{
		"code": 200,
		"data": map[string]any{
			"title":      "测试文章",
			"source":     "测试来源",
			"editor":     "编辑B",
			"body":       "<p>正文内容</p><br/>更多内容",
			"keywords":   []string{"kw1", "kw2"},
			"tags":       []map[string]string{{"name": "tag1"}},
			"replyCount": 42,
			"ptime":      "1718286600",
			"digest":     "摘要",
		},
	}
	b, _ := json.Marshal(payload)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	c := newArticleTestClient(srv)
	detail, err := c.Article(context.Background(), "TESTDOCID123456")
	if err != nil {
		t.Fatal(err)
	}
	if detail.DocID != "TESTDOCID123456" {
		t.Errorf("docid = %q, want TESTDOCID123456", detail.DocID)
	}
	if detail.Title != "测试文章" {
		t.Errorf("title = %q", detail.Title)
	}
	if detail.Source != "测试来源" {
		t.Errorf("source = %q", detail.Source)
	}
	if detail.CommentCount != 42 {
		t.Errorf("comment_count = %d, want 42", detail.CommentCount)
	}
	if len(detail.Keywords) != 2 {
		t.Errorf("keywords len = %d, want 2", len(detail.Keywords))
	}
	if len(detail.Tags) != 1 || detail.Tags[0] != "tag1" {
		t.Errorf("tags = %v", detail.Tags)
	}
	if detail.Body == "" {
		t.Error("body should not be empty after HTML strip")
	}
}

func TestArticleFromURL(t *testing.T) {
	payload := map[string]any{
		"code": 200,
		"data": map[string]any{
			"title":      "URL test",
			"source":     "src",
			"keywords":   []string{},
			"tags":       []map[string]string{},
			"replyCount": 0,
			"ptime":      "1718286600",
		},
	}
	b, _ := json.Marshal(payload)

	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	c := newArticleTestClient(srv)
	_, err := c.Article(context.Background(), "https://www.163.com/dy/article/URLTEST1234567.html")
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/touch/reconstruct/article/info/URLTEST1234567.json" {
		t.Errorf("unexpected path: %s", gotPath)
	}
}

func TestArticleNotFound(t *testing.T) {
	payload := map[string]any{"code": 404, "data": map[string]any{}}
	b, _ := json.Marshal(payload)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	c := newArticleTestClient(srv)
	_, err := c.Article(context.Background(), "NOTFOUNDDOCID00")
	if err == nil {
		t.Fatal("expected error for code 404, got nil")
	}
}

func TestArticleSendsUserAgent(t *testing.T) {
	payload := map[string]any{
		"code": 200,
		"data": map[string]any{"title": "t", "source": "s", "ptime": "0", "keywords": []string{}, "tags": []map[string]string{}},
	}
	b, _ := json.Marshal(payload)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("missing User-Agent on article request")
		}
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	c := newArticleTestClient(srv)
	_, _ = c.Article(context.Background(), "AGENTTEST123456")
}
