// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

package http

import (
	"net/http"
)

// Error represent error response from InfluxDBServer or http error
type Error struct {
	StatusCode int
	Code       string
	Message    string
	Err        error
	RetryAfter uint
	Header     http.Header
}

// Error fulfils error interface
func (e *Error) Error() string { _ = "STUB: not implemented"; return "" }

func (e *Error) Unwrap() error { _ = "STUB: not implemented"; return nil }

// HeaderToString generates a string value from the Header property.  Useful in logging.
func (e *Error) HeaderToString(selected []string) string { _ = "STUB: not implemented"; return "" }

// NewError returns newly created Error initialised with nested error and default values
func NewError(err error) *Error { _ = "STUB: not implemented"; return nil }
