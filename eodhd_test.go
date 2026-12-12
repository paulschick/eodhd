// Copyright (c) Paul Schick
// SPDX-License-Identifier: MPL-2.0

package eodhd

import (
	"bytes"
	"log"
	"math"
	"net/http"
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

func TestResponse_SetHeaderValues_MalformedHeaders(t *testing.T) {
	var buf bytes.Buffer
	origOut := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(origOut)

	h := make(http.Header)
	h.Set(RateLimitHeader, "not-a-number")
	h.Set(RateLimitRemainingHeader, "also-bad")

	resp := &Response{Response: &http.Response{Header: h}}
	resp.SetHeaderValues()

	if resp.RateLimit != 0 || resp.RateLimitRemaining != 0 {
		t.Errorf("expected zero values on malformed headers, got %d / %d", resp.RateLimit, resp.RateLimitRemaining)
	}
	logged := buf.String()
	if !strings.Contains(logged, RateLimitHeader) || !strings.Contains(logged, RateLimitRemainingHeader) {
		t.Errorf("expected malformed header warnings in log, got %q", logged)
	}
}
