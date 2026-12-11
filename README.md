# eodhd

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/paulschick/eodhd.svg)](https://pkg.go.dev/github.com/paulschick/eodhd)

Go API wrapper for the [EODHD (End of Day Historical Data)](https://eodhd.com/financial-apis/) financial API, with built-in rate limiting, automatic retries, and support for both CSV and JSON response formats.

## Installation

```bash
go get github.com/paulschick/eodhd
```

## Quick Start

```go
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/paulschick/eodhd"
)

func main() {
	client, err := eodhd.NewClient(os.Getenv("EODHD_API_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	bars, resp, err := client.OhlcvService.GetOhlcv(
		"AAPL",
		eodhd.GetPtrString("US"),
		eodhd.GetFormatJson(),
		&from,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Fetched %d bars (rate limit remaining: %d/%d)\n",
		len(bars), resp.RateLimitRemaining, resp.RateLimit)
}
```

## Supported Endpoints

| Service | Method | Description |
|---------|--------|-------------|
| `client.OhlcvService` | `GetOhlcv(symbol, countryCode, format, from, to)` | Historical end-of-day OHLCV bars for a single ticker |
| `client.BulkEodService` | `GetBulkEod(exchange, format)` | Bulk end-of-day prices for an entire exchange |
| `client.TickerService` | `GetTickers(exchangeCode, format)` | List of all tickers traded on an exchange |
| `client.ExchangesService` | `GetExchanges()` | List of all supported financial exchanges |

More runnable examples are available in [`cmd/examples/`](cmd/examples/).

## Configuration Options

### Response Formats

Most endpoints accept a `*eodhd.RequestFormat` argument (defaulting to CSV when `nil`):

- `eodhd.GetFormatCsv()` — CSV format
- `eodhd.GetFormatJson()` — JSON format

### Rate Limiting

The client automatically configures a token-bucket rate limiter from the `X-RateLimit-Limit` header returned by the first API response. By default it uses 75% of the reported per-minute limit (`DefaultRateLimitPercent`) with a 25% burst (`DefaultBurstPercent`). You can adjust this with `SetPercentOfRateLimit`:

```go
client, err := eodhd.NewClient(
	apiToken,
	eodhd.SetPercentOfRateLimit(0.85),
)
```

Transient `429` and `5xx` responses are retried automatically with jittered backoff.

## API Documentation

For full endpoint specifications, exchange codes, and API token details, see the [EODHD Financial APIs Documentation](https://eodhd.com/financial-apis/).

## License

This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.
