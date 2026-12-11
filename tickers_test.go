// Copyright (c) Paul Schick
// SPDX-License-Identifier: MPL-2.0

package eodhd

import (
	"net/url"
	"testing"
)

func TestTickerParams_BuildPath(t *testing.T) {
	p := NewTickerParamsDefault("test-token")
	baseURL, _ := url.Parse("https://eodhd.com/api")
	expected := "https://eodhd.com/api/exchange-symbol-list/US?api_token=test-token&fmt=csv"
	u, _ := p.BuildPath(baseURL)
	if u != expected {
		t.Errorf("expected %s, got %s", expected, u)
	}
}

func TestTickerService_GetTickers_Validation(t *testing.T) {
	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := c.TickerService.GetTickers("", nil); err == nil {
		t.Error("expected error for empty exchangeCode")
	}
	if _, _, err := c.TickerService.GetTickers("  ", nil); err == nil {
		t.Error("expected error for whitespace exchangeCode")
	}

	baseURL, _ := url.Parse("https://eodhd.com/api")
	p := &TickerParams{ApiToken: "test-token", Format: GetFormatCsv()}
	if _, err := p.BuildPath(baseURL); err == nil {
		t.Error("expected error for nil ExchangeCode in BuildPath")
	}
}
