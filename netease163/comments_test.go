package netease163_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/netease163-cli/netease163"
)

func newCommentTestClient(ts *httptest.Server) *netease163.Client {
	cfg := netease163.DefaultConfig()
	cfg.CommentBaseURL = ts.URL
	cfg.Rate = 0
	return netease163.NewClient(cfg)
}

func TestCommentsParseResponse(t *testing.T) {
	payload := map[string]any{
		"code": 200,
		"data": map[string]any{
			"hotComments": []map[string]any{
				{
					"commentId":  "C001",
					"content":    "Great article!",
					"likes":      100,
					"replys":     5,
					"createTime": int64(1718286700000),
					"userInfo":   map[string]string{"nickname": "User1", "avatar": ""},
				},
				{
					"commentId":  "C002",
					"content":    "Interesting read",
					"likes":      50,
					"replys":     2,
					"createTime": int64(1718200000000),
					"userInfo":   map[string]string{"nickname": "User2", "avatar": ""},
				},
			},
			"totalCount": 500,
		},
	}
	b, _ := json.Marshal(payload)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	c := newCommentTestClient(srv)
	comments, err := c.Comments(context.Background(), "TESTDOCID123456", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(comments) != 2 {
		t.Fatalf("got %d comments, want 2", len(comments))
	}
	if comments[0].CommentID != "C001" {
		t.Errorf("comment_id = %q", comments[0].CommentID)
	}
	if comments[0].Content != "Great article!" {
		t.Errorf("content = %q", comments[0].Content)
	}
	if comments[0].Likes != 100 {
		t.Errorf("likes = %d", comments[0].Likes)
	}
	if comments[0].Nickname != "User1" {
		t.Errorf("nickname = %q", comments[0].Nickname)
	}
	if comments[0].TotalCount != 500 {
		t.Errorf("total_count = %d, want 500", comments[0].TotalCount)
	}
}

func TestCommentsFromURL(t *testing.T) {
	payload := map[string]any{
		"code": 200,
		"data": map[string]any{"hotComments": []map[string]any{}, "totalCount": 0},
	}
	b, _ := json.Marshal(payload)

	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	c := newCommentTestClient(srv)
	_, err := c.Comments(context.Background(), "https://www.163.com/dy/article/URLTEST1234567.html", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotPath, "URLTEST1234567") {
		t.Errorf("path %q does not contain URLTEST1234567", gotPath)
	}
}

func TestCommentsLimit(t *testing.T) {
	payload := map[string]any{
		"code": 200,
		"data": map[string]any{
			"hotComments": []map[string]any{
				{"commentId": "C1", "content": "c1", "likes": 1, "replys": 0, "createTime": int64(0), "userInfo": map[string]string{"nickname": "u1"}},
				{"commentId": "C2", "content": "c2", "likes": 2, "replys": 0, "createTime": int64(0), "userInfo": map[string]string{"nickname": "u2"}},
				{"commentId": "C3", "content": "c3", "likes": 3, "replys": 0, "createTime": int64(0), "userInfo": map[string]string{"nickname": "u3"}},
			},
			"totalCount": 3,
		},
	}
	b, _ := json.Marshal(payload)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	c := newCommentTestClient(srv)
	comments, err := c.Comments(context.Background(), "TESTLIMIT1234567", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(comments) != 2 {
		t.Fatalf("got %d comments with limit=2, want 2", len(comments))
	}
}

func TestCommentsSendsReferer(t *testing.T) {
	payload := map[string]any{
		"code": 200,
		"data": map[string]any{"hotComments": []map[string]any{}, "totalCount": 0},
	}
	b, _ := json.Marshal(payload)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Referer") == "" {
			t.Error("missing Referer header on comments request")
		}
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	c := newCommentTestClient(srv)
	_, _ = c.Comments(context.Background(), "REFERERTEST12345", 0)
}
