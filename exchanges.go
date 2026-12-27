// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/google/go-querystring/query"
)

// ExchangesService provides access to EODHD exchange listings and schedules.
type ExchangesService struct {
	c RequestClient
}

// ExchangeParams holds query parameters for the exchanges list endpoint.
type ExchangeParams struct {
	ApiToken string        `url:"api_token"`
	Format   RequestFormat `url:"fmt"`
}

// NewExchangeParams creates ExchangeParams for the given API token using JSON format.
func NewExchangeParams(apiToken string) *ExchangeParams {
	return &ExchangeParams{
		ApiToken: apiToken,
		Format:   formatJson,
	}
}

// GetEncoded encodes the ExchangeParams into a URL query string.
func (e *ExchangeParams) GetEncoded() (string, error) {
	q, err := query.Values(e)
	if err != nil {
		return "", err
	}
	return q.Encode(), nil
}

// BuildPath constructs the full exchanges-list request URL from baseUrl.
func (e *ExchangeParams) BuildPath(baseUrl *url.URL) (string, error) {
	basePath := "exchanges-list/"
	bURLCopy := *baseUrl
	bURL := &bURLCopy
	bURL = bURL.JoinPath(basePath)
	encoded, err := e.GetEncoded()
	if err != nil {
		return "", err
	}
	bURL.RawQuery = encoded
	return bURL.String(), nil
}

// Exchange represents a financial exchange returned by the exchanges list endpoint.
type Exchange struct {
	Name         string `json:"Name"`
	Code         string `json:"Code"`
	OperatingMIC string `json:"OperatingMIC"`
	Country      string `json:"Country"`
	Currency     string `json:"Currency"`
	CountryISO2  string `json:"CountryISO2"`
	CountryISO3  string `json:"CountryISO3"`
}

// NewExchangesService creates a new ExchangesService backed by c.
func NewExchangesService(c RequestClient) *ExchangesService {
	return &ExchangesService{
		c: c,
	}
}

// GetExchanges fetches the list of all supported exchanges from EODHD.
// Cancelling ctx ends the rate-limit wait, the request and any pending retry.
func (e *ExchangesService) GetExchanges(ctx context.Context) ([]*Exchange, *Response, error) {
	exchangeParams := NewExchangeParams(e.c.GetApiToken())
	u, err := exchangeParams.BuildPath(e.c.GetBaseUrl())
	if err != nil {
		return nil, nil, err
	}
	req, err := e.c.NewGetRequest(ctx, u, nil)
	if err != nil {
		return nil, nil, err
	}

	var data []*Exchange
	res, err := e.c.Do(req, &data)
	if err != nil {
		return nil, res, err
	}

	return data, res, nil
}

// ExchangeDetails describes an exchange's schedule in its local time zone.
// ExchangeHolidays is keyed by date in YYYY-MM-DD format.
type ExchangeDetails struct {
	Name             string                     `json:"Name"`
	Code             string                     `json:"Code"`
	Timezone         string                     `json:"Timezone"`
	TradingHours     TradingHours               `json:"TradingHours"`
	ExchangeHolidays map[string]ExchangeHoliday `json:"ExchangeHolidays"`
}

// TradingHours describes regular and optional sessions in HH:MM:SS format.
// An absent session has nil start and end times.
type TradingHours struct {
	Open            string  `json:"Open"`
	Close           string  `json:"Close"`
	WorkingDays     string  `json:"WorkingDays"`
	PreMarketOpen   *string `json:"PreMarketOpen,omitempty"`
	PreMarketClose  *string `json:"PreMarketClose,omitempty"`
	AfterHoursOpen  *string `json:"AfterHoursOpen,omitempty"`
	AfterHoursClose *string `json:"AfterHoursClose,omitempty"`
	LunchBreakStart *string `json:"LunchBreakStart,omitempty"`
	LunchBreakEnd   *string `json:"LunchBreakEnd,omitempty"`
}

// ExchangeHoliday describes a holiday and its closing time on shortened days.
type ExchangeHoliday struct {
	Holiday    string  `json:"Holiday"`
	Type       string  `json:"Type"`
	EarlyClose *string `json:"EarlyClose,omitempty"`
}

// GetExchangeDetails fetches trading hours and holidays for one v2 exchange
// code. Some codes (such as XHKG) differ from those returned by GetExchanges.
func (e *ExchangesService) GetExchangeDetails(ctx context.Context, code string) (*ExchangeDetails, *Response, error) {
	if strings.TrimSpace(code) == "" {
		return nil, nil, errors.New("exchange code is required")
	}
	segment, err := escapePathSegment(code)
	if err != nil {
		return nil, nil, err
	}
	u := e.c.GetBaseUrl().JoinPath("v2", "exchange-details", segment)
	u.RawQuery, err = NewExchangeParams(e.c.GetApiToken()).GetEncoded()
	if err != nil {
		return nil, nil, err
	}
	req, err := e.c.NewGetRequest(ctx, u.String(), nil)
	if err != nil {
		return nil, nil, err
	}
	var result struct {
		Data *ExchangeDetails `json:"data"`
	}
	resp, err := e.c.Do(req, &result)
	if err != nil {
		return nil, resp, err
	}
	if result.Data == nil {
		return nil, resp, errors.New("exchange details response missing data")
	}
	return result.Data, resp, nil
}
