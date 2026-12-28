// SPDX-License-Identifier: MIT

package eodhd

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

const (
	liveCSVHeader = "code,timestamp,gmtoffset,open,high,low,close,volume,previousClose,change,change_p\n"
	liveAAPLRow   = "AAPL.US,1798135200,0,343.575,345.83,342.6005,345.67,11663053,342.43,3.24,0.9462\n"
)

func TestLiveService_GetQuotes(t *testing.T) {
	aapl := &LiveQuote{
		Code: "AAPL.US", Timestamp: 1798135200, Open: 343.575, High: 345.83, Low: 342.6005,
		Close: 345.67, Volume: 11663053, PreviousClose: 342.43, Change: 3.24, ChangePercent: 0.9462,
	}
	for _, tc := range []struct {
		name, path, body string
		symbols          []string
		query            url.Values
		want             []*LiveQuote
	}{
		{
			name: "one symbol", path: "/api/real-time/AAPL.US",
			symbols: []string{"AAPL.US"},
			query:   url.Values{"api_token": {"test-token"}, "fmt": {"csv"}},
			body:    liveCSVHeader + liveAAPLRow,
			want:    []*LiveQuote{aapl},
		},
		{
			name: "repeated symbol returned once", path: "/api/real-time/AAPL.US",
			symbols: []string{"AAPL.US", "AAPL.US"},
			query:   url.Values{"api_token": {"test-token"}, "fmt": {"csv"}, "s": {"AAPL.US"}},
			body:    liveCSVHeader + liveAAPLRow,
			want:    []*LiveQuote{aapl},
		},
		{
			name: "multiple symbols", path: "/api/real-time/AAPL.US",
			symbols: []string{"AAPL.US", "TSLA.US", "AMZN.US"},
			query:   url.Values{"api_token": {"test-token"}, "fmt": {"csv"}, "s": {"TSLA.US,AMZN.US"}},
			body: liveCSVHeader + liveAAPLRow +
				"TSLA.US,1798135200,-18000,399,399.41,393,393.52,12991997,394.02,-0.5,-0.1269\n" +
				"AMZN.US,1798135200,0,274.83,275.58,273.16,274.21,13783554,273.24,0.97,0.355\n",
			want: []*LiveQuote{
				aapl,
				{Code: "TSLA.US", Timestamp: 1798135200, GMTOffset: -18000, Open: 399, High: 399.41, Low: 393,
					Close: 393.52, Volume: 12991997, PreviousClose: 394.02, Change: -0.5, ChangePercent: -0.1269},
				{Code: "AMZN.US", Timestamp: 1798135200, Open: 274.83, High: 275.58, Low: 273.16,
					Close: 274.21, Volume: 13783554, PreviousClose: 273.24, Change: 0.97, ChangePercent: 0.355},
			},
		},
		{
			name: "raw symbols and empty result", path: "/api/real-time/EX%2FA.US",
			symbols: []string{"EX/A.US", "X&Y+Z.US"},
			query:   url.Values{"api_token": {"test-token"}, "fmt": {"csv"}, "s": {"X&Y+Z.US"}},
			body:    liveCSVHeader,
			want:    []*LiveQuote{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.EscapedPath() != tc.path || !reflect.DeepEqual(r.URL.Query(), tc.query) {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			c, err := NewClient("test-token", SetBaseURL(srv.URL+"/api"))
			if err != nil {
				t.Fatal(err)
			}
			got, resp, err := c.LiveService.GetQuotes(t.Context(), tc.symbols)
			if err != nil || resp == nil || got == nil || len(got) != len(tc.want) {
				t.Fatalf("GetQuotes: got %v, %v, %v", got, resp, err)
			}
			for i, want := range tc.want {
				if got[i] == nil || *got[i] != *want {
					t.Errorf("quote %d = %+v, want %+v", i, got[i], want)
				}
			}
		})
	}
}

func TestLiveService_RejectsInvalidSymbols(t *testing.T) {
	c, requests := newErrorPathClient(t, http.NotFound)
	for _, tc := range []struct {
		symbols []string
		want    string
	}{
		{nil, "at least one symbol"},
		{[]string{}, "at least one symbol"},
		{[]string{""}, "single nonblank ticker"},
		{[]string{"AAPL.US", " \t"}, "single nonblank ticker"},
		{[]string{"AAPL.US,TSLA.US"}, "single nonblank ticker"},
		{[]string{"AAPL.US", "TSLA.US,AMZN.US"}, "single nonblank ticker"},
		{[]string{"."}, "path segment"},
		{[]string{".."}, "path segment"},
	} {
		got, resp, err := c.LiveService.GetQuotes(t.Context(), tc.symbols)
		if got != nil || resp != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("GetQuotes(%q) = %v, %v, %v, want error containing %q", tc.symbols, got, resp, err, tc.want)
		}
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("sent %d requests for invalid symbols", n)
	}
}

func TestLiveService_ContextCanceled(t *testing.T) {
	c, requests := newErrorPathClient(t, http.NotFound)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	got, resp, err := c.LiveService.GetQuotes(ctx, []string{"AAPL.US"})
	if got != nil || resp != nil || !errors.Is(err, context.Canceled) || requests.Load() != 0 {
		t.Fatalf("canceled request: got %v, %v, %v, sent %d", got, resp, err, requests.Load())
	}
}

func TestLiveService_ErrorsKeepResponse(t *testing.T) {
	var apiErr *APIError
	var csvErr *csv.ParseError
	var numErr *strconv.NumError
	for _, tc := range []struct {
		name    string
		symbols []string
		status  int
		body    string
		target  any
	}{
		{"API error", []string{"AAPL.US"}, http.StatusNotFound, "unknown symbol", &apiErr},
		{"malformed CSV", []string{"AAPL.US"}, http.StatusOK, "code,close\nAAPL.US,\"123\n", &csvErr},
		{"empty body", []string{"AAPL.US"}, http.StatusOK, "", nil},
		{"all NA", []string{"NOTREAL.US"}, http.StatusOK,
			liveCSVHeader + "NA,NA,NA,NA,NA,NA,NA,NA,NA,NA,NA\n", &numErr},
		{"NA after a valid quote", []string{"AAPL.US", "NOTREAL.US"}, http.StatusOK,
			liveCSVHeader + liveAAPLRow + "NOTREAL.US,0,0,NA,NA,NA,NA,NA,NA,NA,NA\n", &numErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := newErrorPathClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			})
			got, resp, err := c.LiveService.GetQuotes(t.Context(), tc.symbols)
			if got != nil || resp == nil || resp.StatusCode != tc.status || err == nil {
				t.Fatalf("GetQuotes: got %v, %v, %v", got, resp, err)
			}
			if tc.target != nil && !errors.As(err, tc.target) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
