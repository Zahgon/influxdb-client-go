// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

package http

import (
	"crypto/tls"
	"net/http"
)

// Options holds http configuration properties for communicating with InfluxDB server
type Options struct {
	// HTTP client. Default is http.DefaultClient.
	httpClient *http.Client
	// doer is an http Doer - if set it overrides httpClient
	doer Doer
	// Flag whether http client was created internally
	ownClient bool
	// TLS configuration for secure connection. Default nil
	tlsConfig *tls.Config
	// HTTP request timeout in sec. Default 20
	httpRequestTimeout uint
	// Application name in the User-Agent HTTP header string
	appName string
}

// HTTPClient returns the http.Client that is configured to be used
// for HTTP requests. It will return the one that has been set using
// SetHTTPClient or it will construct a default client using the
// other configured options.
// HTTPClient panics if SetHTTPDoer was called.
func (o *Options) HTTPClient() *http.Client { _ = "STUB: not implemented"; return nil }

// SetHTTPClient will configure the http.Client that is used
// for HTTP requests. If set to nil, an HTTPClient will be
// generated.
//
// Setting the HTTPClient will cause the other HTTP options
// to be ignored.
// In case of UsersAPI.SignIn() is used, HTTPClient.Jar will be used for storing session cookie.
func (o *Options) SetHTTPClient(c *http.Client) *Options { _ = "STUB: not implemented"; return nil }

// OwnHTTPClient returns true of HTTP client was created internally. False if it was set externally.
func (o *Options) OwnHTTPClient() bool {
	_ = "STUB: not implemented"

	// Doer allows proving custom Do for HTTP operations
	return false
}

type Doer interface {
	Do(*http.Request) (*http.Response, error)
}

// SetHTTPDoer will configure the http.Client that is used
// for HTTP requests. If set to nil, this has no effect.
//
// Setting the HTTPDoer will cause the other HTTP options
// to be ignored.
func (o *Options) SetHTTPDoer(d Doer) *Options { _ = "STUB: not implemented"; return nil }

// HTTPDoer returns actual Doer if set, or http.Client
func (o *Options) HTTPDoer() Doer { _ = "STUB: not implemented"; return *new(Doer) }

// TLSConfig returns tls.Config
func (o *Options) TLSConfig() *tls.Config {
	_ = "STUB: not implemented"

	// SetTLSConfig sets TLS configuration for secure connection
	return nil
}

func (o *Options) SetTLSConfig(tlsConfig *tls.Config) *Options {
	_ = "STUB: not implemented"
	return nil
}

// HTTPRequestTimeout returns HTTP request timeout
func (o *Options) HTTPRequestTimeout() uint { _ = "STUB: not implemented"; return 0 }

// SetHTTPRequestTimeout sets HTTP request timeout in sec
func (o *Options) SetHTTPRequestTimeout(httpRequestTimeout uint) *Options {
	_ = "STUB: not implemented"
	return nil
}

// ApplicationName returns application name used in the User-Agent HTTP header
func (o *Options) ApplicationName() string {
	_ = "STUB: not implemented"

	// SetApplicationName sets an application name to the User-Agent HTTP header
	return ""
}

func (o *Options) SetApplicationName(appName string) *Options {
	_ = "STUB: not implemented"
	return nil
}

// DefaultOptions returns Options object with default values
func DefaultOptions() *Options { _ = "STUB: not implemented"; return nil }
