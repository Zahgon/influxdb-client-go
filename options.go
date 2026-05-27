// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

package influxdb2

import (
	"crypto/tls"
	nethttp "net/http"
	"time"

	"github.com/influxdata/influxdb-client-go/v2/api/http"
	"github.com/influxdata/influxdb-client-go/v2/api/write"
)

// Options holds configuration properties for communicating with InfluxDB server
type Options struct {
	// LogLevel to filter log messages. Each level mean to log all categories bellow. 0 error, 1 - warning, 2 - info, 3 - debug
	logLevel uint
	// Writing options
	writeOptions *write.Options
	// Http options
	httpOptions *http.Options
}

// BatchSize returns size of batch
func (o *Options) BatchSize() uint { _ = "STUB: not implemented"; return 0 }

// SetBatchSize sets number of points sent in single request
func (o *Options) SetBatchSize(batchSize uint) *Options { _ = "STUB: not implemented"; return nil }

// FlushInterval returns flush interval in ms
func (o *Options) FlushInterval() uint { _ = "STUB: not implemented"; return 0 }

// SetFlushInterval sets flush interval in ms in which is buffer flushed if it has not been already written
func (o *Options) SetFlushInterval(flushIntervalMs uint) *Options {
	_ = "STUB: not implemented"
	return nil
}

// RetryInterval returns the retry interval in ms
func (o *Options) RetryInterval() uint { _ = "STUB: not implemented"; return 0 }

// SetRetryInterval sets retry interval in ms, which is set if not sent by server
func (o *Options) SetRetryInterval(retryIntervalMs uint) *Options {
	_ = "STUB: not implemented"
	return nil
}

// MaxRetries returns maximum count of retry attempts of failed writes, default 5.
func (o *Options) MaxRetries() uint { _ = "STUB: not implemented"; return 0 }

// SetMaxRetries sets maximum count of retry attempts of failed writes.
// Setting zero value disables retry strategy.
func (o *Options) SetMaxRetries(maxRetries uint) *Options { _ = "STUB: not implemented"; return nil }

// RetryBufferLimit returns retry buffer limit
func (o *Options) RetryBufferLimit() uint { _ = "STUB: not implemented"; return 0 }

// SetRetryBufferLimit sets maximum number of points to keep for retry. Should be multiple of BatchSize.
func (o *Options) SetRetryBufferLimit(retryBufferLimit uint) *Options {
	_ = "STUB: not implemented"
	return nil
}

// MaxRetryInterval returns the maximum delay between each retry attempt in milliseconds, default 125,000.
func (o *Options) MaxRetryInterval() uint { _ = "STUB: not implemented"; return 0 }

// SetMaxRetryInterval sets the maximum delay between each retry attempt in millisecond.
func (o *Options) SetMaxRetryInterval(maxRetryIntervalMs uint) *Options {
	_ = "STUB: not implemented"
	return nil
}

// MaxRetryTime returns the maximum total retry timeout in millisecond, default 180,000.
func (o *Options) MaxRetryTime() uint { _ = "STUB: not implemented"; return 0 }

// SetMaxRetryTime sets the maximum total retry timeout in millisecond.
func (o *Options) SetMaxRetryTime(maxRetryTimeMs uint) *Options {
	_ = "STUB: not implemented"
	return nil
}

// ExponentialBase returns the base for the exponential retry delay. Default 2.
func (o *Options) ExponentialBase() uint { _ = "STUB: not implemented"; return 0 }

// SetExponentialBase sets the base for the exponential retry delay.
func (o *Options) SetExponentialBase(exponentialBase uint) *Options {
	_ = "STUB: not implemented"
	return nil
}

// LogLevel returns log level
func (o *Options) LogLevel() uint {
	_ = "STUB: not implemented"

	// SetLogLevel set level to filter log messages. Each level mean to log all categories bellow. Default is ErrorLevel.
	// There are four level constant int the log package in this library:
	//   - ErrorLevel
	//   - WarningLevel
	//   - InfoLevel
	//   - DebugLevel
	//
	// The DebugLevel will print also content of writen batches, queries.
	// The InfoLevel prints HTTP requests info, among others.
	// Set log.Log to nil in order to completely disable logging.
	return 0
}

func (o *Options) SetLogLevel(logLevel uint) *Options { _ = "STUB: not implemented"; return nil }

// Precision returns time precision for writes
func (o *Options) Precision() time.Duration { _ = "STUB: not implemented"; return *new(time.Duration) }

// SetPrecision sets time precision to use in writes for timestamp. In unit of duration: time.Nanosecond, time.Microsecond, time.Millisecond, time.Second
func (o *Options) SetPrecision(precision time.Duration) *Options {
	_ = "STUB: not implemented"
	return nil
}

// UseGZip returns true if write request are gzip`ed
func (o *Options) UseGZip() bool { _ = "STUB: not implemented"; return false }

// SetUseGZip specifies whether to use GZip compression in write requests.
func (o *Options) SetUseGZip(useGZip bool) *Options { _ = "STUB: not implemented"; return nil }

// HTTPClient returns the http.Client that is configured to be used
// for HTTP requests. It will return the one that has been set using
// SetHTTPClient or it will construct a default client using the
// other configured options.
func (o *Options) HTTPClient() *nethttp.Client { _ = "STUB: not implemented"; return nil }

// SetHTTPClient will configure the http.Client that is used
// for HTTP requests. If set to nil, an HTTPClient will be
// generated.
//
// Setting the HTTPClient will cause the other HTTP options
// to be ignored.
// In case of UsersAPI.SignIn() is used, HTTPClient.Jar will be used for storing session cookie.
func (o *Options) SetHTTPClient(c *nethttp.Client) *Options { _ = "STUB: not implemented"; return nil }

// TLSConfig returns TLS config
func (o *Options) TLSConfig() *tls.Config { _ = "STUB: not implemented"; return nil }

// SetTLSConfig sets TLS configuration for secure connection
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

// WriteOptions returns write related options
func (o *Options) WriteOptions() *write.Options { _ = "STUB: not implemented"; return nil }

// HTTPOptions returns HTTP related options
func (o *Options) HTTPOptions() *http.Options { _ = "STUB: not implemented"; return nil }

// AddDefaultTag adds a default tag. DefaultTags are added to each written point.
// If a tag with the same key already exist it is overwritten.
// If a point already defines such a tag, it is left unchanged
func (o *Options) AddDefaultTag(key, value string) *Options { _ = "STUB: not implemented"; return nil }

// ApplicationName returns application name used in the User-Agent HTTP header
func (o *Options) ApplicationName() string { _ = "STUB: not implemented"; return "" }

// SetApplicationName sets an application name to the User-Agent HTTP header
func (o *Options) SetApplicationName(appName string) *Options {
	_ = "STUB: not implemented"
	return nil
}

// DefaultOptions returns Options object with default values
func DefaultOptions() *Options { _ = "STUB: not implemented"; return nil }
