// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"
)

func TestNewsService_GetNews(t *testing.T) {
	from := time.Date(2025, 1, 10, 15, 30, 0, 0, time.UTC)
	to := time.Date(2025, 1, 20, 8, 0, 0, 0, time.UTC)

	for _, tc := range []struct {
		name    string
		options *NewsOptions
		want    url.Values
	}{
		{
			name:    "nil options",
			options: nil,
			want:    url.Values{},
		},
		{
			name:    "zero options",
			options: &NewsOptions{},
			want:    url.Values{},
		},
		{
			name:    "symbol and limit",
			options: &NewsOptions{Symbol: "AAPL.US", Limit: 10},
			want:    url.Values{"s": {"AAPL.US"}, "limit": {"10"}},
		},
		{
			name:    "topic only",
			options: &NewsOptions{Topic: "technology"},
			want:    url.Values{"t": {"technology"}},
		},
		{
			name: "all filters and boundary window",
			options: &NewsOptions{
				Symbol: "BRK/B.US",
				Topic:  "earnings & guidance",
				From:   &from,
				To:     &to,
				Limit:  1000,
				Offset: 9000,
			},
			want: url.Values{
				"s":      {"BRK/B.US"},
				"t":      {"earnings & guidance"},
				"from":   {"2025-01-10"},
				"to":     {"2025-01-20"},
				"limit":  {"1000"},
				"offset": {"9000"},
			},
		},
		{
			name:    "default limit max offset",
			options: &NewsOptions{Offset: 9950},
			want:    url.Values{"offset": {"9950"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.want.Set("api_token", "test-token")
			tc.want.Set("fmt", "json")

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.EscapedPath() != "/api/news" || !reflect.DeepEqual(r.URL.Query(), tc.want) {
					t.Errorf("unexpected request %s %s (want query %v)", r.Method, r.URL, tc.want)
				}
				_, _ = io.WriteString(w, `[]`)
			}))
			defer srv.Close()

			c, err := NewClient("test-token", SetBaseURL(srv.URL+"/api/"))
			if err != nil {
				t.Fatal(err)
			}

			articles, resp, err := c.NewsService.GetNews(t.Context(), tc.options)
			if err != nil || resp == nil || articles == nil || len(articles) != 0 {
				t.Fatalf("GetNews returned %+v, %v, %v", articles, resp, err)
			}
		})
	}
}

func TestNewsService_DecodesArticles(t *testing.T) {
	c, _ := newErrorPathClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-RateLimit-Limit", "1000")
		w.Header().Set("X-RateLimit-Remaining", "995")
		_, _ = io.WriteString(w, `[
			{
				"date": "2025-01-15T14:30:00+00:00",
				"title": "Apple Reports Record Quarter",
				"content": "Full article text.",
				"link": "https://example.test/news/1",
				"symbols": ["AAPL.US", "MSFT.US"],
				"tags": ["TECHNOLOGY", "EARNINGS"],
				"sentiment": {"polarity": 0.85, "neg": 0.02, "neu": 0.78, "pos": 0.2}
			},
			{
				"date": "2025-01-14T09:00:00+00:00",
				"title": "Unscored Brief",
				"content": "No sentiment available.",
				"link": "https://example.test/news/2",
				"symbols": ["AAPL.US"],
				"tags": [],
				"sentiment": null
			}
		]`)
	})

	got, resp, err := c.NewsService.GetNews(t.Context(), &NewsOptions{Symbol: "AAPL.US", Limit: 2})
	if err != nil || resp == nil || resp.RateLimit != 1000 || resp.RateLimitRemaining != 995 || len(got) != 2 {
		t.Fatalf("GetNews returned %+v, %v, %v", got, resp, err)
	}

	want := []*NewsArticle{
		{
			Date:    "2025-01-15T14:30:00+00:00",
			Title:   "Apple Reports Record Quarter",
			Content: "Full article text.",
			Link:    "https://example.test/news/1",
			Symbols: []string{"AAPL.US", "MSFT.US"},
			Tags:    []string{"TECHNOLOGY", "EARNINGS"},
			Sentiment: &NewsSentiment{
				Polarity: 0.85,
				Neg:      0.02,
				Neu:      0.78,
				Pos:      0.2,
			},
		},
		{
			Date:      "2025-01-14T09:00:00+00:00",
			Title:     "Unscored Brief",
			Content:   "No sentiment available.",
			Link:      "https://example.test/news/2",
			Symbols:   []string{"AAPL.US"},
			Tags:      []string{},
			Sentiment: nil,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("articles = %+v, %+v; want %+v, %+v", got[0], got[1], want[0], want[1])
	}
}

func TestNewsService_RejectsInvalidOptionsBeforeRequest(t *testing.T) {
	c, count := newErrorPathClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `[]`)
	})

	early := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	late := early.AddDate(0, 0, 1)

	for _, tc := range []struct {
		name    string
		options *NewsOptions
	}{
		{"blank symbol", &NewsOptions{Symbol: " \t"}},
		{"multiple symbols", &NewsOptions{Symbol: "AAPL.US,TSLA.US"}},
		{"blank topic", &NewsOptions{Topic: " \n"}},
		{"negative limit", &NewsOptions{Limit: -1}},
		{"limit above max", &NewsOptions{Limit: 1001}},
		{"negative offset", &NewsOptions{Offset: -1}},
		{"offset plus explicit limit above 10000", &NewsOptions{Offset: 9991, Limit: 10}},
		{"offset plus default limit above 10000", &NewsOptions{Offset: 9951}},
		{"from after to", &NewsOptions{From: &late, To: &early}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, resp, err := c.NewsService.GetNews(t.Context(), tc.options)
			if data != nil || resp != nil || err == nil {
				t.Errorf("expected validation error; got %+v, %v, %v", data, resp, err)
			}
		})
	}

	if n := count.Load(); n != 0 {
		t.Errorf("sent %d requests for invalid options, want 0", n)
	}
}

func TestNewsService_Errors(t *testing.T) {
	for _, tc := range []struct {
		code int
		body string
	}{
		{http.StatusUnprocessableEntity, "invalid news parameters"},
		{http.StatusOK, `[{"title":`},
	} {
		t.Run(fmt.Sprint(tc.code), func(t *testing.T) {
			c, _ := newErrorPathClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.code)
				_, _ = io.WriteString(w, tc.body)
			})
			data, resp, err := c.NewsService.GetNews(t.Context(), nil)
			if data != nil || resp == nil || resp.StatusCode != tc.code || err == nil {
				t.Fatalf("got %+v, %v, %v", data, resp, err)
			}
			if tc.code == http.StatusOK {
				var syntax *json.SyntaxError
				if !errors.As(err, &syntax) {
					t.Errorf("want JSON syntax error; got %v", err)
				}
			} else {
				var apiErr *APIError
				if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.code || apiErr.Body != tc.body {
					t.Errorf("want API error retaining response; got %v", err)
				}
			}
		})
	}
}

func TestNewsService_ContextCanceled(t *testing.T) {
	c, count := newErrorPathClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `[]`)
	})

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	data, resp, err := c.NewsService.GetNews(ctx, &NewsOptions{Symbol: "AAPL.US"})
	if !errors.Is(err, context.Canceled) || data != nil || resp != nil {
		t.Fatalf("got (%v, %v, %v), want context.Canceled", data, resp, err)
	}
	if n := count.Load(); n != 0 {
		t.Errorf("sent %d requests with canceled context, want 0", n)
	}
}
