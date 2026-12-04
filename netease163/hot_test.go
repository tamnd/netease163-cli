package netease163_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const mockHotJS = `var data=[
  {"title":"热点文章一","docurl":"https://www.163.com/dy/article/HOTARTICLE0001.html","source":"新华社","time":"1718286600","digest":"hot digest 1","channelname":"要闻"},
  {"title":"热点文章二","docurl":"https://www.163.com/dy/article/HOTARTICLE0002.html","source":"人民日报","time":"1718200000","digest":"hot digest 2","channelname":"要闻"}
];`

func TestHotParseArticles(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockHotJS))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	articles, err := c.Hot(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 2 {
		t.Fatalf("got %d articles, want 2", len(articles))
	}
	if articles[0].Title != "热点文章一" {
		t.Errorf("title = %q", articles[0].Title)
	}
	if articles[0].Rank != 1 {
		t.Errorf("rank = %d, want 1", articles[0].Rank)
	}
	if articles[1].Rank != 2 {
		t.Errorf("second rank = %d, want 2", articles[1].Rank)
	}
}

func TestHotLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockHotJS))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	articles, err := c.Hot(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 1 {
		t.Fatalf("got %d articles with limit=1, want 1", len(articles))
	}
}

func TestHotURLPath(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(mockHotJS))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.Hot(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/special/0001386F/news_hot.js" {
		t.Errorf("unexpected path: %s", gotPath)
	}
}
