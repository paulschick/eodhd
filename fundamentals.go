// SPDX-License-Identifier: MIT

package eodhd

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
)

// FundamentalsService provides access to EODHD company fundamentals.
type FundamentalsService struct {
	c RequestClient
}

// NewFundamentalsService creates a FundamentalsService backed by c.
func NewFundamentalsService(c RequestClient) *FundamentalsService {
	return &FundamentalsService{c: c}
}

// StockOverview holds the two fundamentals sections returned by GetOverview.
// Missing or null fields are nil, so reported zeros remain distinguishable.
type StockOverview struct {
	General    *StockGeneral    `json:"General"`
	Highlights *StockHighlights `json:"Highlights"`
}

// StockGeneral describes a common stock and its issuer.
// Listings and Officers retain the API's JSON for each collection.
type StockGeneral struct {
	Code                  *string          `json:"Code"`
	Type                  *string          `json:"Type"`
	Name                  *string          `json:"Name"`
	Exchange              *string          `json:"Exchange"`
	ExchangeMarket        *string          `json:"ExchangeMarket"`
	CurrencyCode          *string          `json:"CurrencyCode"`
	CurrencyName          *string          `json:"CurrencyName"`
	CurrencySymbol        *string          `json:"CurrencySymbol"`
	CountryName           *string          `json:"CountryName"`
	CountryISO            *string          `json:"CountryISO"`
	OpenFIGI              *string          `json:"OpenFigi"`
	ISIN                  *string          `json:"ISIN"`
	LEI                   *string          `json:"LEI"`
	PrimaryTicker         *string          `json:"PrimaryTicker"`
	CUSIP                 *string          `json:"CUSIP"`
	CIK                   *string          `json:"CIK"`
	EmployerIDNumber      *string          `json:"EmployerIdNumber"`
	FiscalYearEnd         *string          `json:"FiscalYearEnd"`
	IPODate               *string          `json:"IPODate"`
	InternationalDomestic *string          `json:"InternationalDomestic"`
	Sector                *string          `json:"Sector"`
	Industry              *string          `json:"Industry"`
	GicSector             *string          `json:"GicSector"`
	GicGroup              *string          `json:"GicGroup"`
	GicIndustry           *string          `json:"GicIndustry"`
	GicSubIndustry        *string          `json:"GicSubIndustry"`
	HomeCategory          *string          `json:"HomeCategory"`
	IsDelisted            *bool            `json:"IsDelisted"`
	DelistedDate          *string          `json:"DelistedDate"`
	Description           *string          `json:"Description"`
	Address               *string          `json:"Address"`
	AddressData           *CompanyAddress  `json:"AddressData"`
	Listings              *json.RawMessage `json:"Listings"`
	Officers              *json.RawMessage `json:"Officers"`
	Phone                 *string          `json:"Phone"`
	WebURL                *string          `json:"WebURL"`
	LogoURL               *string          `json:"LogoURL"`
	FullTimeEmployees     *int             `json:"FullTimeEmployees"`
	UpdatedAt             *string          `json:"UpdatedAt"`
}

// CompanyAddress holds the individual parts of the issuer's address.
type CompanyAddress struct {
	Street  *string `json:"Street"`
	City    *string `json:"City"`
	State   *string `json:"State"`
	Country *string `json:"Country"`
	ZIP     *string `json:"ZIP"`
}

// StockHighlights contains financial metrics and earnings estimates for a common stock.
type StockHighlights struct {
	MarketCapitalization       *float64 `json:"MarketCapitalization"`
	MarketCapitalizationMln    *float64 `json:"MarketCapitalizationMln"`
	EBITDA                     *float64 `json:"EBITDA"`
	PERatio                    *float64 `json:"PERatio"`
	PEGRatio                   *float64 `json:"PEGRatio"`
	WallStreetTargetPrice      *float64 `json:"WallStreetTargetPrice"`
	BookValue                  *float64 `json:"BookValue"`
	DividendShare              *float64 `json:"DividendShare"`
	DividendYield              *float64 `json:"DividendYield"`
	EarningsShare              *float64 `json:"EarningsShare"`
	EPSEstimateCurrentYear     *float64 `json:"EPSEstimateCurrentYear"`
	EPSEstimateNextYear        *float64 `json:"EPSEstimateNextYear"`
	EPSEstimateNextQuarter     *float64 `json:"EPSEstimateNextQuarter"`
	EPSEstimateCurrentQuarter  *float64 `json:"EPSEstimateCurrentQuarter"`
	MostRecentQuarter          *string  `json:"MostRecentQuarter"`
	ProfitMargin               *float64 `json:"ProfitMargin"`
	OperatingMarginTTM         *float64 `json:"OperatingMarginTTM"`
	ReturnOnAssetsTTM          *float64 `json:"ReturnOnAssetsTTM"`
	ReturnOnEquityTTM          *float64 `json:"ReturnOnEquityTTM"`
	RevenueTTM                 *float64 `json:"RevenueTTM"`
	RevenuePerShareTTM         *float64 `json:"RevenuePerShareTTM"`
	QuarterlyRevenueGrowthYOY  *float64 `json:"QuarterlyRevenueGrowthYOY"`
	GrossProfitTTM             *float64 `json:"GrossProfitTTM"`
	DilutedEPSTTM              *float64 `json:"DilutedEpsTTM"`
	QuarterlyEarningsGrowthYOY *float64 `json:"QuarterlyEarningsGrowthYOY"`
}

// GetOverview fetches only General and Highlights for a common stock in JSON.
// Pass the raw symbol and exchange code separately. A nil countryCode selects US.
func (s *FundamentalsService) GetOverview(ctx context.Context, symbol string, countryCode *string) (*StockOverview, *Response, error) {
	if strings.TrimSpace(symbol) == "" {
		return nil, nil, errors.New("symbol is required")
	}
	country := defaultCountryCode
	if countryCode != nil {
		country = *countryCode
		if strings.TrimSpace(country) == "" {
			return nil, nil, errors.New("country code must not be blank")
		}
	}
	segment, err := escapePathSegment(symbol + "." + country)
	if err != nil {
		return nil, nil, err
	}
	u := s.c.GetBaseUrl().JoinPath("v1.1", "fundamentals", segment)
	u.RawQuery = url.Values{
		"api_token": {s.c.GetApiToken()},
		"filter":    {"General,Highlights"},
		"fmt":       {string(formatJson)},
	}.Encode()
	req, err := s.c.NewGetRequest(ctx, u.String(), nil)
	if err != nil {
		return nil, nil, err
	}

	var overview StockOverview
	resp, err := s.c.Do(req, &overview)
	if err != nil {
		return nil, resp, err
	}
	return &overview, resp, nil
}
