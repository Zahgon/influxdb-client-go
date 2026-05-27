// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

package write

import (
	"time"
)

// Options holds write configuration properties
type Options struct {
	// Maximum number of points sent to server in single request. Default 5000
	batchSize uint
	// Interval, in ms, in which is buffer flushed if it has not been already written (by reaching batch size) . Default 1000ms
	flushInterval uint
	// Precision to use in writes for timestamp. In unit of duration: time.Nanosecond, time.Microsecond, time.Millisecond, time.Second
	// Default time.Nanosecond
	precision time.Duration
	// Whether to use GZip compression in requests. Default false
	useGZip bool
	// Tags added to each point during writing. If a point already has a tag with the same key, it is left unchanged.
	defaultTags map[string]string
	// Default retry interval in ms, if not sent by server. Default 5,000.
	retryInterval uint
	// Maximum count of retry attempts of failed writes, default 5.
	maxRetries uint
	// Maximum number of points to keep for retry. Should be multiple of BatchSize. Default 50,000.
	retryBufferLimit uint
	// The maximum delay between each retry attempt in milliseconds, default 125,000.
	maxRetryInterval uint
	// The maximum total retry timeout in millisecond, default 180,000.
	maxRetryTime uint
	// The base for the exponential retry delay
	exponentialBase uint
	// InfluxDB Enterprise write consistency as explained in https://docs.influxdata.com/enterprise_influxdb/v1.9/concepts/clustering/#write-consistency
	consistency Consistency
}

const (
	// ConsistencyOne requires at least one data node acknowledged a write.
	ConsistencyOne Consistency = "one"

	// ConsistencyAll requires all data nodes to acknowledge a write.
	ConsistencyAll Consistency = "all"

	// ConsistencyQuorum requires a quorum of data nodes to acknowledge a write.
	ConsistencyQuorum Consistency = "quorum"

	// ConsistencyAny allows for hinted hand off, potentially no write happened yet.
	ConsistencyAny Consistency = "any"
)

// Consistency defines enum for allows consistency values for InfluxDB Enterprise, as explained  https://docs.influxdata.com/enterprise_influxdb/v1.9/concepts/clustering/#write-consistency
type Consistency string

// BatchSize returns size of batch
func (o *Options) BatchSize() uint {
	_ = "STUB: not implemented"

	// SetBatchSize sets number of points sent in single request
	return 0
}

func (o *Options) SetBatchSize(batchSize uint) *Options { _ = "STUB: not implemented"; return nil }

// FlushInterval returns flush interval in ms
func (o *Options) FlushInterval() uint { _ = "STUB: not implemented"; return 0 }

// SetFlushInterval sets flush interval in ms in which is buffer flushed if it has not been already written
func (o *Options) SetFlushInterval(flushIntervalMs uint) *Options {
	_ = "STUB: not implemented"
	return nil
}

// RetryInterval returns the default retry interval in ms, if not sent by server. Default 5,000.
func (o *Options) RetryInterval() uint { _ = "STUB: not implemented"; return 0 }

// SetRetryInterval sets the time to wait before retry unsuccessful write in ms, if not sent by server
func (o *Options) SetRetryInterval(retryIntervalMs uint) *Options {
	_ = "STUB: not implemented"
	return nil
}

// MaxRetries returns maximum count of retry attempts of failed writes, default 5.
func (o *Options) MaxRetries() uint { _ = "STUB: not implemented"; return 0 }

// SetMaxRetries sets maximum count of retry attempts of failed writes.
// Setting zero value disables retry strategy.
func (o *Options) SetMaxRetries(maxRetries uint) *Options { _ = "STUB: not implemented"; return nil }

// RetryBufferLimit returns retry buffer limit.
func (o *Options) RetryBufferLimit() uint { _ = "STUB: not implemented"; return 0 }

// SetRetryBufferLimit sets maximum number of points to keep for retry. Should be multiple of BatchSize.
func (o *Options) SetRetryBufferLimit(retryBufferLimit uint) *Options {
	_ = "STUB: not implemented"
	return nil
}

// MaxRetryInterval returns the maximum delay between each retry attempt in milliseconds, default 125,000.
func (o *Options) MaxRetryInterval() uint { _ = "STUB: not implemented"; return 0 }

// SetMaxRetryInterval sets the maximum delay between each retry attempt in millisecond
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
func (o *Options) SetExponentialBase(retryExponentialBase uint) *Options {
	_ = "STUB: not implemented"
	return nil
}

// Precision returns time precision for writes
func (o *Options) Precision() time.Duration {
	_ = "STUB: not implemented"

	// SetPrecision sets time precision to use in writes for timestamp. In unit of duration: time.Nanosecond, time.Microsecond, time.Millisecond, time.Second
	return *new(time.Duration)
}

func (o *Options) SetPrecision(precision time.Duration) *Options {
	_ = "STUB: not implemented"
	return nil
}

// UseGZip returns true if write request are gzip`ed
func (o *Options) UseGZip() bool {
	_ = "STUB: not implemented"

	// SetUseGZip specifies whether to use GZip compression in write requests.
	return false
}

func (o *Options) SetUseGZip(useGZip bool) *Options { _ = "STUB: not implemented"; return nil }

// AddDefaultTag adds a default tag. DefaultTags are added to each written point.
// If a tag with the same key already exist it is overwritten.
// If a point already defines such a tag, it is left unchanged.
func (o *Options) AddDefaultTag(key, value string) *Options { _ = "STUB: not implemented"; return nil }

// DefaultTags returns set of default tags
func (o *Options) DefaultTags() map[string]string { _ = "STUB: not implemented"; return nil }

// Consistency returns consistency for param value
func (o *Options) Consistency() Consistency {
	_ = "STUB: not implemented"
	return *

	// SetConsistency allows setting InfluxDB Enterprise write consistency, as explained in https://docs.influxdata.com/enterprise_influxdb/v1.9/concepts/clustering/#write-consistency */
	new(Consistency)
}

func (o *Options) SetConsistency(consistency Consistency) *Options {
	_ = "STUB: not implemented"
	return nil
}

// DefaultOptions returns Options object with default values
func DefaultOptions() *Options { _ = "STUB: not implemented"; return nil }
