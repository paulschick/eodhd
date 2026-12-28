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
	"strings"
	"testing"
	"time"
)

func TestIntradayService_GetIntraday(t *testing.T) {
	from := time.Date(2021, 8, 2, 9, 30, 0, 0, time.FixedZone("EDT", -4*60*60))
	to := from.Add(5 * time.Minute)
	zero := 0.0
	volume := 1234.0
	const csvHeader = "Timestamp,Gmtoffset,Datetime,Open,High,Low,Close,Volume\n"
	for _, tc := range []struct {
		name, path, interval string
		country              *string
		format               *RequestFormat
		from, to             *time.Time
		query                url.Values
		body                 string
		want                 []*IntradayBar
	}{
		{
			name: "defaults preserve null and zero volume", path: "/api/intraday/EX%2FA.US",
			query: url.Values{"fmt": {"json"}, "interval": {"5m"}},
			body: `[{"timestamp":1627911000,"gmtoffset":0,"datetime":"2021-08-02 13:30:00","open":10,"high":12,"low":9,"close":11,"volume":null},
				{"timestamp":1627911300,"volume":0}]`,
			want: []*IntradayBar{
				{Timestamp: 1627911000, DateTime: "2021-08-02 13:30:00", Open: 10, High: 12, Low: 9, Close: 11},
				{Timestamp: 1627911300, Volume: &zero},
			},
		},
		{
			name: "CSV with UTC seconds and escaped exchange", path: "/api/intraday/EX%2FA.X%2FY",
			interval: "1m", country: GetPtrString("X/Y"), format: GetFormatCsv(), from: &from, to: &to,
			query: url.Values{"fmt": {"csv"}, "interval": {"1m"}, "from": {"1627911000"}, "to": {"1627911300"}},
			body: csvHeader +
				"1627911000,-14400,\"2021-08-02 13:30:00\",10,12,9,11,1234\n" +
				"1627911060,0,\"2021-08-02 13:31:00\",11,11,11,11,\n",
			want: []*IntradayBar{
				{Timestamp: 1627911000, GMTOffset: -14400, DateTime: "2021-08-02 13:30:00", Open: 10, High: 12, Low: 9, Close: 11, Volume: &volume},
				{Timestamp: 1627911060, DateTime: "2021-08-02 13:31:00", Open: 11, High: 11, Low: 11, Close: 11, Volume: &zero},
			},
		},
		{
			name: "from only", path: "/api/intraday/EX%2FA.US",
			interval: "1h", format: GetFormatJson(), from: &from,
			query: url.Values{"fmt": {"json"}, "interval": {"1h"}, "from": {"1627911000"}},
			body:  `[{"gmtoffset":3600,"volume":1234}]`,
			want:  []*IntradayBar{{GMTOffset: 3600, Volume: &volume}},
		},
		{
			name: "empty JSON with to only", path: "/api/intraday/EX%2FA.US", to: &to,
			query: url.Values{"fmt": {"json"}, "interval": {"5m"}, "to": {"1627911300"}},
			body:  "[]", want: []*IntradayBar{},
		},
		{
			name: "empty CSV", path: "/api/intraday/EX%2FA.US", format: GetFormatCsv(),
			query: url.Values{"fmt": {"csv"}, "interval": {"5m"}},
			body:  csvHeader, want: []*IntradayBar{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.query.Set("api_token", "test-token")
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.EscapedPath() != tc.path || !reflect.DeepEqual(r.URL.Query(), tc.query) {
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
				}
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			c, err := NewClient("test-token", SetBaseURL(srv.URL+"/api"))
			if err != nil {
				t.Fatal(err)
			}
			got, resp, err := c.IntradayService.GetIntraday(t.Context(), "EX/A", tc.country, tc.interval, tc.format, tc.from, tc.to)
			if err != nil || resp == nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("GetIntraday = %#v, %v, %v, want %#v", got, resp, err, tc.want)
			}
		})
	}
}

func TestIntradayService_TimeWindows(t *testing.T) {
	for _, tc := range []struct {
		interval string
		days     int
	}{{"1m", 120}, {"5m", 600}, {"1h", 7200}, {"", 600}} {
		name := tc.interval
		if name == "" {
			name = "default"
		}
		t.Run(name, func(t *testing.T) {
			c, count := newErrorPathClient(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, "[]")
			})
			from := time.Unix(0, 0).UTC()
			end := from.AddDate(0, 0, tc.days)
			for _, to := range []time.Time{from, end, end.Add(time.Second - time.Nanosecond)} {
				if _, _, err := c.IntradayService.GetIntraday(t.Context(), "AAPL", nil, tc.interval, nil, &from, &to); err != nil {
					t.Fatalf("to = %v, got %v", to, err)
				}
			}
			over := end.Add(time.Second)
			got, resp, err := c.IntradayService.GetIntraday(t.Context(), "AAPL", nil, tc.interval, nil, &from, &over)
			if err == nil || got != nil || resp != nil || count.Load() != 3 {
				t.Fatalf("expected local rejection above %d days, got %v, %v, %v (%d requests)", tc.days, got, resp, err, count.Load())
			}
		})
	}
}

func TestIntradayService_InvalidInputs(t *testing.T) {
	c, count := newErrorPathClient(t, http.NotFound)
	first := time.Unix(1234, 0)
	later := first.Add(time.Second)
	badFormat := RequestFormat("xml")
	for _, tc := range []struct {
		symbol   string
		country  *string
		interval string
		format   *RequestFormat
		from, to *time.Time
		want     string
	}{
		{symbol: " \t", want: "symbol"},
		{symbol: "AAPL", country: GetPtrString(" "), want: "country code"},
		{symbol: "AAPL", interval: "15m", want: "interval"},
		{symbol: "AAPL", format: &badFormat, want: "format"},
		{symbol: "AAPL", from: &later, to: &first, want: "from time"},
	} {
		got, resp, err := c.IntradayService.GetIntraday(t.Context(), tc.symbol, tc.country, tc.interval, tc.format, tc.from, tc.to)
		if err == nil || !strings.Contains(err.Error(), tc.want) || got != nil || resp != nil {
			t.Errorf("invalid input %+v returned %v, %v, %v", tc, got, resp, err)
		}
	}
	var nilCtx context.Context
	if _, _, err := c.IntradayService.GetIntraday(nilCtx, "AAPL", nil, "", nil, nil, nil); err == nil {
		t.Error("expected an error for a nil context")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	got, resp, err := c.IntradayService.GetIntraday(ctx, "AAPL", nil, "", nil, nil, nil)
	if !errors.Is(err, context.Canceled) || got != nil || resp != nil {
		t.Errorf("canceled request returned %v, %v, %v", got, resp, err)
	}
	if n := count.Load(); n != 0 {
		t.Fatalf("invalid inputs sent %d requests", n)
	}
}

func TestIntradayService_ErrorsKeepResponse(t *testing.T) {
	from := time.Unix(1627911000, 0)
	for _, code := range []int{http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusOK} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			c, _ := newErrorPathClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(code)
				_, _ = io.WriteString(w, "bad data")
			})
			got, resp, err := c.IntradayService.GetIntraday(t.Context(), "AAPL", nil, "1m", nil, &from, nil)
			if got != nil || resp == nil || resp.StatusCode != code || err == nil {
				t.Fatalf("got %v, %v, %v", got, resp, err)
			}
			var apiErr *APIError
			if code != http.StatusOK && (!errors.As(err, &apiErr) || apiErr.StatusCode != code || apiErr.Body != "bad data") {
				t.Fatalf("unexpected API error %v", err)
			}
		})
	}
}
