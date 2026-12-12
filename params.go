// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import "net/url"

type Params interface {
	GetEncoded() (string, error)
	BuildPath(baseUrl *url.URL) (string, error)
}
