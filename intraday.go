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

// IntradayBar holds prices and volume for one interval. Prices are unadjusted
// for splits and dividends. Timestamp is the interval start in Unix seconds.
type IntradayBar struct {
	Timestamp int64   `json:"timestamp" csv:"Timestamp"`
	GMTOffset int     `json:"gmtoffset" csv:"Gmtoffset"`
	DateTime  string  `json:"datetime" csv:"Datetime"`
	Open      float64 `json:"open" csv:"Open"`
	High      float64 `json:"high" csv:"High"`
	Low       float64 `json:"low" csv:"Low"`
	Close     float64 `json:"close" csv:"Close"`
	// Volume is nil for JSON null. An empty CSV field decodes to a pointer to zero.
	Volume *float64 `json:"volume" csv:"Volume"`
}

// IntradayService provides access to EODHD intraday price history.
type IntradayService struct {
	c RequestClient
}

// NewIntradayService creates an IntradayService backed by c.
func NewIntradayService(c RequestClient) *IntradayService {
	return &IntradayService{c: c}
}

// GetIntraday fetches bars for a raw symbol and exchange code. A nil countryCode
// selects US. An empty interval selects 5m. A nil format selects JSON to retain
// missing volume values. Times are sent as Unix seconds in UTC.
//
// The client checks the range in whole seconds only when both from and to
// are set. The limit in 24-hour days is 120 for 1m, 600 for 5m and 7,200 for 1h.
// If one bound is nil, EODHD supplies it and may reject the range with HTTP 422.
// If both are nil, EODHD returns the last 120 days.
func (s *IntradayService) GetIntraday(ctx context.Context, symbol string, countryCode *string, interval string, format *RequestFormat, from, to *time.Time) ([]*IntradayBar, *Response, error) {
	if strings.TrimSpace(symbol) == "" {
		return nil, nil, errors.New("symbol is required")
	}
	country := defaultCountryCode
	if countryCode != nil {
		country = *countryCode
		if strings.TrimSpace(country) == "" {
			return nil, nil, errors.New("country code must not be blank")
		}
	}
	segment, err := escapePathSegment(symbol + "." + country)
	if err != nil {
		return nil, nil, err
	}

	if interval == "" {
		interval = "5m"
	}
	if err := validateIntradayRange(interval, from, to); err != nil {
		return nil, nil, err
	}
	if format == nil {
		format = GetFormatJson()
	}
	if *format != formatJson && *format != formatCSV {
		return nil, nil, errors.New("intraday format must be json or csv")
	}

	u := s.c.GetBaseUrl().JoinPath("intraday", segment)
	q := url.Values{
		"api_token": {s.c.GetApiToken()},
		"fmt":       {string(*format)},
		"interval":  {interval},
	}
	if from != nil {
		q.Set("from", strconv.FormatInt(from.Unix(), 10))
	}
	if to != nil {
		q.Set("to", strconv.FormatInt(to.Unix(), 10))
	}
	u.RawQuery = q.Encode()
	req, err := s.c.NewGetRequest(ctx, u.String(), nil)
	if err != nil {
		return nil, nil, err
	}
	bars := []*IntradayBar{}
	resp, err := s.c.Do(req, &bars)
	if err != nil {
		return nil, resp, err
	}
	return bars, resp, nil
}

func validateIntradayRange(interval string, from, to *time.Time) error {
	var days int
	switch interval {
	case "1m":
		days = 120
	case "5m":
		days = 600
	case "1h":
		days = 7200
	default:
		return errors.New("intraday interval must be 1m, 5m or 1h")
	}
	if from == nil || to == nil {
		return nil
	}
	start, end := from.Truncate(time.Second), to.Truncate(time.Second)
	if start.After(end) {
		return errors.New("from time must not be after to time")
	}
	if end.Sub(start) > time.Duration(days)*24*time.Hour {
		return fmt.Errorf("intraday range for %s must not exceed %d days", interval, days)
	}
	return nil
}
