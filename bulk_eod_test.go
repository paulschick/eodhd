// Copyright (c) Paul Schick
// SPDX-License-Identifier: MPL-2.0

package eodhd

import (
	"net/url"
	"testing"
)

func TestBulkEodParams_BuildPath(t *testing.T) {
	uStr := "https://eodhd.com/api"
	baseURL, _ := url.Parse(uStr)
	p := NewBulkEodParams("test-token", GetPtrString("US"), GetFormatJson())
	u, err := p.BuildPath(baseURL)
	if err != nil {
		t.Error(err)
	}
	expected := "https://eodhd.com/api/eod-bulk-last-day/US?api_token=test-token&fmt=json"
	if expected != u {
		t.Errorf("expected %s, got %s", expected, u)
	}
}

func TestBulkEodService_GetBulkEod_Validation(t *testing.T) {
	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}

	empty := ""
	if _, _, err := c.BulkEodService.GetBulkEod(&empty, nil); err == nil {
		t.Error("expected error for empty exchange")
	}
	ws := "   "
	if _, _, err := c.BulkEodService.GetBulkEod(&ws, nil); err == nil {
		t.Error("expected error for whitespace exchange")
	}
}
