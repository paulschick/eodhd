package eodhd

import (
	"net/url"
	"testing"
	"time"
)

func TestOhlcvParams_BuildPath(t *testing.T) {
	p := &OhlcvParams{
		ApiToken:    "test-token",
		Format:      GetFormatCsv(),
		FromTime:    GetPtrTime(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)),
		Symbol:      "AAPL",
		CountryCode: "US",
	}

	u, _ := url.Parse("https://eodhd.com/api")
	expected := "https://eodhd.com/api/eod/AAPL.US?api_token=test-token&fmt=csv&from=2024-01-01"

	result, err := p.BuildPath(u)
	if err != nil {
		t.Error(err)
	}

	if expected != result {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestOhlcvService_GetOhlcv_Validation(t *testing.T) {
	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := c.OhlcvService.GetOhlcv("", nil, nil, nil, nil); err == nil {
		t.Error("expected error for empty symbol")
	}
	if _, _, err := c.OhlcvService.GetOhlcv("   ", nil, nil, nil, nil); err == nil {
		t.Error("expected error for whitespace symbol")
	}
	emptyCountry := ""
	if _, _, err := c.OhlcvService.GetOhlcv("AAPL", &emptyCountry, nil, nil, nil); err == nil {
		t.Error("expected error for empty country code")
	}
	from := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, _, err := c.OhlcvService.GetOhlcv("AAPL", nil, nil, &from, &to); err == nil {
		t.Error("expected error when from date is after to date")
	}
}
