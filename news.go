// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultNewsLimit = 50
	maxNewsLimit     = 1000
	maxNewsWindow    = 10000
)

// NewsOptions filters financial news results. The zero value uses the API defaults.
type NewsOptions struct {
	// Symbol filters by ticker (for example, "AAPL.US"). Multiple tickers may be comma-separated.
	Symbol string
	// Topic filters by news topic tag (for example, "technology" or "earnings").
	Topic string
	// From is the earliest article date to include (formatted as YYYY-MM-DD).
	From *time.Time
	// To is the latest article date to include (formatted as YYYY-MM-DD).
	To *time.Time
	// Limit is the maximum number of articles to return (1–1000). Zero uses the API default of 50.
	Limit int
	// Offset is the number of articles to skip for pagination (must be nonnegative).
	// Offset plus the effective limit (Limit, or 50 when Limit is zero) must not exceed 10,000.
	Offset int
}

// NewsSentiment holds the sentiment scores returned for a financial news article.
type NewsSentiment struct {
	Polarity float64 `json:"polarity"`
	Neg      float64 `json:"neg"`
	Neu      float64 `json:"neu"`
	Pos      float64 `json:"pos"`
}

// NewsArticle represents one item from the EODHD financial news feed.
// Date is an ISO 8601 timestamp as returned by the API.
type NewsArticle struct {
	Date      string         `json:"date"`
	Title     string         `json:"title"`
	Content   string         `json:"content"`
	Link      string         `json:"link"`
	Symbols   []string       `json:"symbols"`
	Tags      []string       `json:"tags"`
	Sentiment *NewsSentiment `json:"sentiment"`
}

// NewsService provides access to the EODHD financial news feed endpoint.
type NewsService struct {
	c RequestClient
}

// NewNewsService creates a NewsService backed by c.
func NewNewsService(c RequestClient) *NewsService {
	return &NewsService{c: c}
}

// GetNews fetches financial news articles matching options in JSON format.
// Pass nil options to use the API defaults (50 latest articles).
// Cancelling ctx ends the rate-limit wait, the request and any pending retry.
func (s *NewsService) GetNews(ctx context.Context, options *NewsOptions) ([]*NewsArticle, *Response, error) {
	q := url.Values{}
	q.Set("api_token", s.c.GetApiToken())
	q.Set("fmt", string(formatJson))

	if options != nil {
		if options.Symbol != "" {
			if strings.TrimSpace(options.Symbol) == "" {
				return nil, nil, errors.New("news symbol must not be blank")
			}
			q.Set("s", options.Symbol)
		}
		if options.Topic != "" {
			if strings.TrimSpace(options.Topic) == "" {
				return nil, nil, errors.New("news topic must not be blank")
			}
			q.Set("t", options.Topic)
		}
		if options.Limit < 0 || options.Limit > maxNewsLimit {
			return nil, nil, fmt.Errorf("news limit must be between 1 and %d, or zero for the default", maxNewsLimit)
		}
		if options.Offset < 0 {
			return nil, nil, errors.New("news offset must not be negative")
		}
		effectiveLimit := options.Limit
		if effectiveLimit == 0 {
			effectiveLimit = defaultNewsLimit
		}
		if options.Offset+effectiveLimit > maxNewsWindow {
			return nil, nil, fmt.Errorf("news offset plus limit must not exceed %d", maxNewsWindow)
		}
		if options.From != nil {
			q.Set("from", options.From.Format(urlDateFormat))
		}
		if options.To != nil {
			q.Set("to", options.To.Format(urlDateFormat))
		}
		if options.From != nil && options.To != nil && q.Get("from") > q.Get("to") {
			return nil, nil, errors.New("from date must not be after to date")
		}
		if options.Limit != 0 {
			q.Set("limit", strconv.Itoa(options.Limit))
		}
		if options.Offset != 0 {
			q.Set("offset", strconv.Itoa(options.Offset))
		}
	}

	u := s.c.GetBaseUrl().JoinPath("news")
	u.RawQuery = q.Encode()

	req, err := s.c.NewGetRequest(ctx, u.String(), nil)
	if err != nil {
		return nil, nil, err
	}

	var data []*NewsArticle
	resp, err := s.c.Do(req, &data)
	if err != nil {
		return nil, resp, err
	}
	return data, resp, nil
}
