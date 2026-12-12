// Copyright (c) Paul Schick
// SPDX-License-Identifier: MPL-2.0

package eodhd

import (
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClient_ApplyOptions(t *testing.T) {
	c, err := NewClient("test-token", SetPercentOfRateLimit(0.90))
	if err != nil {
		t.Error(err)
	}

	limitRounded := math.Round(c.maxPercentOfLimit*100) / 100
	burstRounded := math.Round(c.limiterBurst*100) / 100

	if limitRounded != 0.90 {
		t.Errorf("expected max rate limit percent to be 0.90, got %f", limitRounded)
	}
	if burstRounded != 0.10 {
		t.Errorf("expected limiter burst to be 0.10, got %f", burstRounded)
	}
}

func TestClient_Do_ErrorStatusCodes(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{name: "unauthorized", status: http.StatusUnauthorized, body: "Invalid API token"},
		{name: "forbidden", status: http.StatusForbidden, body: "Access denied"},
		{name: "not_found", status: http.StatusNotFound, body: "Ticker not found"},
		{name: "rate_limited", status: http.StatusTooManyRequests, body: "Rate limit exceeded"},
		{name: "server_error", status: http.StatusInternalServerError, body: "Internal error"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(RateLimitHeader, "1000")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			c, err := NewClient("test-token")
			if err != nil {
				t.Fatal(err)
			}
			c.client.RetryMax = 0
			c.client.Logger = nil

			req, err := c.NewGetRequest(srv.URL+"/test?fmt=json", nil)
			if err != nil {
				t.Fatal(err)
			}

			var out map[string]interface{}
			resp, err := c.Do(req, &out)
			if err == nil {
				t.Fatalf("expected APIError for status %d, got nil", tc.status)
			}
			if resp == nil || resp.StatusCode != tc.status {
				t.Fatalf("expected response with status %d, got %v", tc.status, resp)
			}

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %T: %v", err, err)
			}
			if apiErr.StatusCode != tc.status {
				t.Errorf("expected status %d, got %d", tc.status, apiErr.StatusCode)
			}
			if apiErr.Body != tc.body {
				t.Errorf("expected body %q, got %q", tc.body, apiErr.Body)
			}
			if !strings.Contains(apiErr.Error(), tc.body) {
				t.Errorf("expected error string %q to contain %q", apiErr.Error(), tc.body)
			}
		})
	}
}

func TestNewClient_EmptyToken(t *testing.T) {
	cases := []struct {
		name  string
		token string
	}{
		{name: "empty", token: ""},
		{name: "whitespace", token: "   \t\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := NewClient(tc.token)
			if err == nil {
				t.Fatalf("expected error for %s token, got nil", tc.name)
			}
			if c != nil {
				t.Errorf("expected nil client on error, got %v", c)
			}
		})
	}
}
