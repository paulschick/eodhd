// SPDX-License-Identifier: MIT

package eodhd

import (
	"context"
	"errors"
	"net/url"
	"strings"
)

// LiveQuote is a delayed quote for one symbol. Open, High, Low and Volume
// cover the session so far. Close is the latest price. Change and ChangePercent
// are relative to the previous session's close. A ChangePercent of 1.5 means
// the price rose 1.5%.
type LiveQuote struct {
	Code          string  `json:"code" csv:"code"`
	Timestamp     int64   `json:"timestamp" csv:"timestamp"` // Unix seconds
	GMTOffset     int     `json:"gmtoffset" csv:"gmtoffset"` // seconds east of UTC
	Open          float64 `json:"open" csv:"open"`
	High          float64 `json:"high" csv:"high"`
	Low           float64 `json:"low" csv:"low"`
	Close         float64 `json:"close" csv:"close"`
	Volume        float64 `json:"volume" csv:"volume"`
	PreviousClose float64 `json:"previousClose" csv:"previousClose"`
	Change        float64 `json:"change" csv:"change"`
	ChangePercent float64 `json:"change_p" csv:"change_p"`
}

// LiveService provides access to EODHD's delayed quotes.
type LiveService struct {
	c RequestClient
}

// NewLiveService creates a LiveService backed by c.
func NewLiveService(c RequestClient) *LiveService {
	return &LiveService{c: c}
}

// GetQuotes fetches the latest quotes for one or more symbols in a single
// request. Stock quotes are delayed by 15–20 minutes. Pass one raw ticker
// per element (for example, "AAPL.US"). EODHD recommends at most 15–20
// symbols per request and counts one API call per symbol.
//
// EODHD may return only one quote for a repeated symbol. Use the Code
// field to match quotes to symbols.
//
// A CSV header with no rows yields an empty slice. An empty body or "NA"
// in a numeric field causes a decoding error. In that case GetQuotes returns
// the HTTP response and no partial quotes.
func (s *LiveService) GetQuotes(ctx context.Context, symbols []string) ([]*LiveQuote, *Response, error) {
	if len(symbols) == 0 {
		return nil, nil, errors.New("at least one symbol is required")
	}
	for _, symbol := range symbols {
		if strings.TrimSpace(symbol) == "" || strings.Contains(symbol, ",") {
			return nil, nil, errors.New("each symbol must be a single nonblank ticker")
		}
	}
	segment, err := escapePathSegment(symbols[0])
	if err != nil {
		return nil, nil, err
	}

	u := s.c.GetBaseUrl().JoinPath("real-time", segment)
	// CSV has the same shape for one or many symbols. JSON switches from an object to an array.
	q := url.Values{
		"api_token": {s.c.GetApiToken()},
		"fmt":       {string(formatCSV)},
	}
	if len(symbols) > 1 {
		q.Set("s", strings.Join(symbols[1:], ","))
	}
	u.RawQuery = q.Encode()
	req, err := s.c.NewGetRequest(ctx, u.String(), nil)
	if err != nil {
		return nil, nil, err
	}

	quotes := []*LiveQuote{}
	resp, err := s.c.Do(req, &quotes)
	if err != nil {
		return nil, resp, err
	}
	return quotes, resp, nil
}
