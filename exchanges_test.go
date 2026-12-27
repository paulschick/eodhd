package eodhd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestExchangeParams_BuildPath(t *testing.T) {
	e := &ExchangeParams{
		ApiToken: "test-token",
		Format:   formatJson,
	}
	u, _ := url.Parse("https://eodhd.com/api")
	expected := "https://eodhd.com/api/exchanges-list/?api_token=test-token&fmt=json"
	result, _ := e.BuildPath(u)
	if expected != result {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestNewExchangeParams(t *testing.T) {
	p := NewExchangeParams("tok")
	if p.ApiToken != "tok" || p.Format != formatJson {
		t.Errorf("unexpected ExchangeParams: %+v", p)
	}
}

func TestExchangesService_GetExchanges(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(RateLimitHeader, "1000")
		_, _ = w.Write([]byte(`[{"Name":"USA Stocks","Code":"US","Country":"USA","Currency":"USD"}]`))
	}))
	defer srv.Close()

	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.setBaseUrl(srv.URL); err != nil {
		t.Fatal(err)
	}

	exchanges, resp, err := c.ExchangesService.GetExchanges(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp == nil || len(exchanges) != 1 || exchanges[0].Code != "US" {
		t.Fatalf("unexpected exchanges result: %+v", exchanges)
	}
}

func TestExchangesService_GetExchangeDetails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.EscapedPath() != "/api/v2/exchange-details/X%2FHKG%25" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.EscapedPath())
		}
		if q := r.URL.Query(); q.Get("fmt") != "json" || q.Get("api_token") != "test-token" {
			t.Error("missing format or token")
		}
		w.Header().Set(RateLimitHeader, "1000")
		_, _ = w.Write([]byte(`{"data":{
			"Name":"Hong Kong","Code":"XHKG","Timezone":"Asia/Hong_Kong",
			"TradingHours":{"Open":"09:30:00","Close":"16:00:00","WorkingDays":"Mon,Tue,Wed,Thu,Fri",
				"LunchBreakStart":"12:00:00","LunchBreakEnd":"13:00:00"},
			"ExchangeHolidays":{"2026-01-01":{"Holiday":"New Year","Type":"Official"},
				"2026-12-24":{"Holiday":"Half day","Type":"EarlyClose","EarlyClose":"12:00:00"}}
		}}`))
	}))
	defer srv.Close()
	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.setBaseUrl(srv.URL + "/api/"); err != nil {
		t.Fatal(err)
	}
	d, resp, err := c.ExchangesService.GetExchangeDetails(context.Background(), "X/HKG%")
	if err != nil {
		t.Fatal(err)
	}
	if resp == nil || d == nil || d.Code != "XHKG" || d.Name != "Hong Kong" || d.Timezone != "Asia/Hong_Kong" {
		t.Fatalf("unexpected exchange: %+v", d)
	}
	h := d.TradingHours
	if h.Open != "09:30:00" || h.PreMarketOpen != nil || h.AfterHoursClose != nil || h.LunchBreakEnd == nil || *h.LunchBreakEnd != "13:00:00" {
		t.Errorf("unexpected sessions: %+v", h)
	}
	full, half := d.ExchangeHolidays["2026-01-01"], d.ExchangeHolidays["2026-12-24"]
	if full.Holiday != "New Year" || full.EarlyClose != nil || half.Type != "EarlyClose" || half.EarlyClose == nil || *half.EarlyClose != "12:00:00" {
		t.Errorf("unexpected holidays: %+v", d.ExchangeHolidays)
	}
}

func TestGetExchangeDetailsInvalidCode(t *testing.T) {
	s := NewExchangesService(nil) // Invalid input must fail before accessing the client.
	for _, code := range []string{"", " \t", ".", ".."} {
		if _, _, err := s.GetExchangeDetails(context.Background(), code); err == nil {
			t.Errorf("accepted invalid code %q", code)
		}
	}
}
