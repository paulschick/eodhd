package eodhd

import (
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

func TestExchangesService_GetExchanges_Validation(t *testing.T) {
	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}
	c.apiToken = ""
	if _, _, err := c.ExchangesService.GetExchanges(); err == nil {
		t.Error("expected error for empty API token")
	}
}
