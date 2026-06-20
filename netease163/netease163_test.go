package netease163_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/netease163-cli/netease163"
)

const mockJSONP = `data_callback([
  {"title":"装修工人走错楼层","docurl":"https://www.163.com/dy/article/KVACHDNB0514D3UH.html","source":"封面新闻","time":"1718286600","digest":"test digest","channelname":"国内"},
  {"title":"另一条新闻","docurl":"https://www.163.com/dy/article/ANOTHER.html","source":"新华社","time":"1718200000","digest":"second digest","channelname":"国内"}
])
`

func newTestClient(ts *httptest.Server) *netease163.Client {
	cfg := netease163.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return netease163.NewClient(cfg)
}

func TestNewsSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(mockJSONP))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.News(context.Background(), "domestic", 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestNewsURLConstruction(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path + "?" + r.URL.RawQuery
		_, _ = w.Write([]byte(mockJSONP))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.News(context.Background(), "domestic", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotPath, "cm_guonei") {
		t.Errorf("URL path %q does not contain cm_guonei", gotPath)
	}
	if !strings.Contains(gotPath, "callback=data_callback") {
		t.Errorf("URL %q missing callback param", gotPath)
	}
}

func TestNewsParseArticles(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockJSONP))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	articles, err := c.News(context.Background(), "domestic", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 2 {
		t.Fatalf("got %d articles, want 2", len(articles))
	}

	a := articles[0]
	if a.Rank != 1 {
		t.Errorf("rank = %d, want 1", a.Rank)
	}
	if a.Title != "装修工人走错楼层" {
		t.Errorf("title = %q", a.Title)
	}
	if a.Source != "封面新闻" {
		t.Errorf("source = %q", a.Source)
	}
	if a.URL != "https://www.163.com/dy/article/KVACHDNB0514D3UH.html" {
		t.Errorf("url = %q", a.URL)
	}
	if a.Date != "2024-06-13" {
		t.Errorf("date = %q, want 2024-06-13", a.Date)
	}
	if a.Digest != "test digest" {
		t.Errorf("digest = %q", a.Digest)
	}

	if articles[1].Rank != 2 {
		t.Errorf("second rank = %d, want 2", articles[1].Rank)
	}
}

func TestNewsLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockJSONP))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	articles, err := c.News(context.Background(), "domestic", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 1 {
		t.Fatalf("got %d articles with limit=1, want 1", len(articles))
	}
}

func TestNewsUnknownChannel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockJSONP))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.News(context.Background(), "invalid-channel", 0)
	if err == nil {
		t.Fatal("expected error for unknown channel, got nil")
	}
}

func TestNewsRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(mockJSONP))
	}))
	defer srv.Close()

	cfg := netease163.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := netease163.NewClient(cfg)

	_, err := c.News(context.Background(), "domestic", 0)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}

func TestChannelsList(t *testing.T) {
	cfg := netease163.DefaultConfig()
	c := netease163.NewClient(cfg)
	channels := c.Channels()
	if len(channels) != 12 {
		t.Fatalf("got %d channels, want 12", len(channels))
	}
	found := false
	for _, ch := range channels {
		if ch.Name == "domestic" && ch.Path == "cm_guonei" {
			found = true
		}
	}
	if !found {
		t.Error("domestic/cm_guonei not found in channels list")
	}
}
