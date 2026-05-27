// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

// Package test provides shared test utils
package test

import (
	"context"
	"io"
	"net/http"
	"sync"
	"testing"

	http2 "github.com/influxdata/influxdb-client-go/v2/api/http"
)

// HTTPService is http.Service implementation for tests
type HTTPService struct {
	serverURL      string
	authorization  string
	lines          []string
	t              *testing.T
	wasGzip        bool
	requestHandler func(url string, body io.Reader) error
	replyError     *http2.Error
	lock           sync.Mutex
	requests       int
}

// WasGzip returns true of request was in GZip format
func (t *HTTPService) WasGzip() bool {
	_ = "STUB: not implemented"

	// SetWasGzip sets wasGzip flag
	return false
}

func (t *HTTPService) SetWasGzip(wasGzip bool) { _ = "STUB: not implemented"; return }

// SetRequestHandler sets custom handler for requests
func (t *HTTPService) SetRequestHandler(fn func(url string, body io.Reader) error) {
	_ = "STUB: not implemented"
	return

	// ServerURL returns testing URL
}

func (t *HTTPService) ServerURL() string {
	_ = "STUB: not implemented"

	// ServerAPIURL returns testing URL
	return ""
}

func (t *HTTPService) ServerAPIURL() string {
	_ = "STUB: not implemented"

	// Authorization returns current authorization header value
	return ""
}

func (t *HTTPService) Authorization() string { _ = "STUB: not implemented"; return "" }

// HTTPClient returns nil for this service
func (t *HTTPService) HTTPClient() *http.Client {
	_ = "STUB: not implemented"

	// Requests returns number of requests
	return nil
}

func (t *HTTPService) Requests() int {
	_ = "STUB: not implemented"

	// Close clears instance
	return 0
}

func (t *HTTPService) Close() { _ = "STUB: not implemented"; return }

// SetReplyError sets Error that will be returned as a response
func (t *HTTPService) SetReplyError(replyError *http2.Error) { _ = "STUB: not implemented"; return }

// ReplyError returns current reply error
func (t *HTTPService) ReplyError() *http2.Error { _ = "STUB: not implemented"; return nil }

// SetAuthorization sets authorization string
func (t *HTTPService) SetAuthorization(_ string) {
	_ = "STUB: not implemented"

	// GetRequest does nothing for this service
	return
}

func (t *HTTPService) GetRequest(_ context.Context, _ string, _ http2.RequestCallback, _ http2.ResponseCallback) *http2.Error {
	_ = "STUB: not implemented"

	// DoHTTPRequest does nothing for this service
	return nil
}

func (t *HTTPService) DoHTTPRequest(_ *http.Request, _ http2.RequestCallback, _ http2.ResponseCallback) *http2.Error {
	_ = "STUB: not implemented"

	// DoHTTPRequestWithResponse does nothing for this service
	return nil
}

func (t *HTTPService) DoHTTPRequestWithResponse(_ *http.Request, _ http2.RequestCallback) (*http.Response, error) {
	_ = "STUB: not implemented"

	// DoPostRequest reads http request, validates URL and stores data in the request
	return nil, nil
}

func (t *HTTPService) DoPostRequest(_ context.Context, url string, body io.Reader, requestCallback http2.RequestCallback, _ http2.ResponseCallback) *http2.Error {
	_ = "STUB: not implemented"
	return nil
}

// DecodeLines parses request body for lines
func (t *HTTPService) DecodeLines(body io.Reader) error { _ = "STUB: not implemented"; return nil }

// Lines returns decoded lines from request
func (t *HTTPService) Lines() []string { _ = "STUB: not implemented"; return nil }

// NewTestService creates new test HTTP service
func NewTestService(t *testing.T, serverURL string) *HTTPService {
	_ = "STUB: not implemented"
	return nil
}
