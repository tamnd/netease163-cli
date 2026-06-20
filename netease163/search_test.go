package netease163_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/netease163-cli/netease163"
)

const mockSearchHTML = `<!DOCTYPE html>
<html>
<body>
<ul class="news-list">
  <li class="news-item">
    <h3 class="news-title"><a href="https://www.163.com/dy/article/SEARCH0000001.html">搜索结果标题一</a></h3>
    <p class="news-source">
      <span class="source">新华社</span>
      <span class="time">2024-06-13</span>
    </p>
    <p class="news-abstract">第一条搜索结果摘要</p>
  </li>
  <li class="news-item">
    <h3 class="news-title"><a href="https://www.163.com/dy/article/SEARCH0000002.html">搜索结果标题二</a></h3>
    <p class="news-source">
      <span class="source">人民日报</span>
      <span class="time">2024-06-12</span>
    </p>
    <p class="news-abstract">第二条搜索结果摘要</p>
  </li>
</ul>
</body>
</html>`

func newSearchTestClient(ts *httptest.Server) *netease163.Client {
	cfg := netease163.DefaultConfig()
	cfg.SearchBaseURL = ts.URL
	cfg.Rate = 0
	return netease163.NewClient(cfg)
}

func TestSearchParseResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockSearchHTML))
	}))
	defer srv.Close()

	c := newSearchTestClient(srv)
	results, err := c.Search(context.Background(), "测试", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if results[0].Title != "搜索结果标题一" {
		t.Errorf("title = %q", results[0].Title)
	}
	if results[0].Source != "新华社" {
		t.Errorf("source = %q", results[0].Source)
	}
	if results[0].Date != "2024-06-13" {
		t.Errorf("date = %q", results[0].Date)
	}
	if results[0].Rank != 1 {
		t.Errorf("rank = %d, want 1", results[0].Rank)
	}
	if results[1].Rank != 2 {
		t.Errorf("second rank = %d, want 2", results[1].Rank)
	}
}

func TestSearchLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockSearchHTML))
	}))
	defer srv.Close()

	c := newSearchTestClient(srv)
	results, err := c.Search(context.Background(), "测试", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results with limit=1, want 1", len(results))
	}
}

func TestSearchURLConstruction(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`<ul class="news-list"></ul>`))
	}))
	defer srv.Close()

	c := newSearchTestClient(srv)
	_, _ = c.Search(context.Background(), "人工智能", 0)
	if !strings.Contains(gotQuery, "keyword=") {
		t.Errorf("query %q missing keyword param", gotQuery)
	}
	if !strings.Contains(gotQuery, "type=news") {
		t.Errorf("query %q missing type=news param", gotQuery)
	}
}

func TestSearchEmptyQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(""))
	}))
	defer srv.Close()

	c := newSearchTestClient(srv)
	_, err := c.Search(context.Background(), "", 0)
	if err == nil {
		t.Fatal("expected error for empty query, got nil")
	}
}

func TestSearchEmptyResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<ul class="news-list"></ul>`))
	}))
	defer srv.Close()

	c := newSearchTestClient(srv)
	results, err := c.Search(context.Background(), "no results query", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Errorf("got %d results, want 0", len(results))
	}
}
