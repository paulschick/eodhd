// SPDX-License-Identifier: MIT

package eodhd

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

func TestFundamentalsService_GetOverview(t *testing.T) {
	for _, tc := range []struct {
		symbol  string
		country *string
		path    string
	}{
		{"AAPL", nil, "/api/v1.1/fundamentals/AAPL.US"},
		{"A/B%", GetPtrString("X/Y?"), "/api/v1.1/fundamentals/A%2FB%25.X%2FY%3F"},
	} {
		t.Run(tc.symbol, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				want := url.Values{"api_token": {"test-token"}, "fmt": {"json"}, "filter": {"General,Highlights"}}
				if r.Method != http.MethodGet || r.URL.EscapedPath() != tc.path || !reflect.DeepEqual(r.URL.Query(), want) {
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
				}
				w.Header().Set(RateLimitHeader, "1000")
				_, _ = io.WriteString(w, `{
					"General":{"Name":"Example Inc.","OperatingMIC":"XNAS","ISIN":null,"IsDelisted":false,"FullTimeEmployees":125},
					"Highlights":{"MarketCapitalization":4000000000000,"PERatio":18.75,"DividendYield":0,"EBITDA":null}
				}`)
			}))
			defer srv.Close()
			c, err := NewClient("test-token", SetBaseURL(srv.URL+"/api"))
			if err != nil {
				t.Fatal(err)
			}
			got, resp, err := c.FundamentalsService.GetOverview(t.Context(), tc.symbol, tc.country)
			if err != nil || resp == nil || resp.RateLimit != 1000 || got == nil || got.General == nil || got.Highlights == nil {
				t.Fatalf("GetOverview returned %+v, %v, %v", got, resp, err)
			}
			g, h := got.General, got.Highlights
			if g.Name == nil || *g.Name != "Example Inc." || g.OperatingMIC == nil || *g.OperatingMIC != "XNAS" ||
				g.ISIN != nil || g.IsDelisted == nil || *g.IsDelisted ||
				g.FullTimeEmployees == nil || *g.FullTimeEmployees != 125 {
				t.Errorf("unexpected profile: %+v", g)
			}
			if h.MarketCapitalization == nil || *h.MarketCapitalization != 4000000000000 || h.PERatio == nil || *h.PERatio != 18.75 ||
				h.DividendYield == nil || *h.DividendYield != 0 || h.EBITDA != nil {
				t.Errorf("unexpected highlights: %+v", h)
			}
		})
	}
}

func TestFundamentalsService_PartialOverview(t *testing.T) {
	c, _ := newErrorPathClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"General":{
			"CIK":"0000000123","IsDelisted":true,"DelistedDate":"2024-06-28",
			"AddressData":{"ZIP":"01234"},"Listings":{"0":{"Code":"EXM"}},
			"Officers":[{"Name":"A. Example"}]
		}}`)
	})
	got, resp, err := c.FundamentalsService.GetOverview(t.Context(), "EXM", nil)
	if err != nil || resp == nil || got == nil || got.General == nil || got.Highlights != nil {
		t.Fatalf("unexpected partial overview: %+v, %v, %v", got, resp, err)
	}
	g := got.General
	if g.CIK == nil || *g.CIK != "0000000123" || g.DelistedDate == nil || *g.DelistedDate != "2024-06-28" {
		t.Errorf("unexpected issuer details: %+v", g)
	}
	if a := g.AddressData; a == nil || a.ZIP == nil || *a.ZIP != "01234" || a.City != nil {
		t.Errorf("unexpected address: %+v", a)
	}
	if g.Listings == nil || string(*g.Listings) != `{"0":{"Code":"EXM"}}` ||
		g.Officers == nil || string(*g.Officers) != `[{"Name":"A. Example"}]` {
		t.Error("nested collections did not retain the original JSON")
	}
}

func TestFundamentalsService_InvalidInput(t *testing.T) {
	c, count := newErrorPathClient(t, http.NotFound)
	for _, tc := range []struct {
		symbol  string
		country *string
	}{
		{"", nil}, {" \t", nil}, {"AAPL", GetPtrString("")}, {"AAPL", GetPtrString(" \t")},
	} {
		got, resp, err := c.FundamentalsService.GetOverview(t.Context(), tc.symbol, tc.country)
		if err == nil || got != nil || resp != nil {
			t.Errorf("invalid input %+v returned %v, %v, %v", tc, got, resp, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	got, resp, err := c.FundamentalsService.GetOverview(ctx, "AAPL", nil)
	if !errors.Is(err, context.Canceled) || got != nil || resp != nil {
		t.Errorf("canceled request returned %v, %v, %v", got, resp, err)
	}
	if n := count.Load(); n != 0 {
		t.Errorf("sent %d requests, want zero", n)
	}
}

func TestFundamentalsService_ErrorsKeepResponse(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{
		{http.StatusForbidden, "plan required"},
		{http.StatusOK, `{"General":{"Code":"AAPL"},"Highlights":{"PERatio":"invalid"}}`},
	} {
		c, _ := newErrorPathClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = io.WriteString(w, tc.body)
		})
		got, resp, err := c.FundamentalsService.GetOverview(t.Context(), "AAPL", nil)
		if err == nil || got != nil || resp == nil || resp.StatusCode != tc.status {
			t.Fatalf("status %d returned %v, %v, %v", tc.status, got, resp, err)
		}
		var apiErr *APIError
		if tc.status != http.StatusOK && (!errors.As(err, &apiErr) || apiErr.Body != tc.body) {
			t.Errorf("unexpected API error %v", err)
		}
	}
}
