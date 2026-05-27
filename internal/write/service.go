// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

// Package write provides service and its stuff
package write

import (
	"context"
	"sync"
	"time"

	http2 "github.com/influxdata/influxdb-client-go/v2/api/http"
	"github.com/influxdata/influxdb-client-go/v2/api/write"
	lp "github.com/influxdata/line-protocol"
)

// Batch holds information for sending points batch
type Batch struct {
	// lines to send
	Batch string
	// retry attempts so far
	RetryAttempts uint
	// true if it was removed from queue
	Evicted bool
	// time when this batch expires
	Expires time.Time
}

// NewBatch creates new batch
func NewBatch(data string, expireDelayMs uint) *Batch { _ = "STUB: not implemented"; return nil }

// BatchErrorCallback is synchronously notified in case non-blocking write fails.
// It returns  true if WriteAPI should continue with retrying, false will discard the batch.
type BatchErrorCallback func(batch *Batch, error2 http2.Error) bool

// Service is responsible for reliable writing of batches
type Service struct {
	org                  string
	bucket               string
	httpService          http2.Service
	url                  string
	lastWriteAttempt     time.Time
	retryQueue           *queue
	lock                 sync.Mutex
	writeOptions         *write.Options
	retryExponentialBase uint
	errorCb              BatchErrorCallback
	retryDelay           uint
	retryAttempts        uint
}

// NewService creates new write service
func NewService(org string, bucket string, httpService http2.Service, options *write.Options) *Service {
	_ = "STUB: not implemented"
	return nil
}

// SetBatchErrorCallback sets callback allowing custom handling of failed writes.
// If callback returns true, failed batch will be retried, otherwise discarded.
func (w *Service) SetBatchErrorCallback(cb BatchErrorCallback) {
	_ = "STUB: not implemented"

	// HandleWrite handles writes of batches and handles retrying.
	// Retrying is triggered by new writes, there is no scheduler.
	// It first checks retry queue, because it has the highest priority.
	// If there are some batches in retry queue, those are written and incoming batch is added to end of retry queue.
	// Immediate write is allowed only in case there was success or not retryable error.
	// Otherwise, delay is checked based on recent batch.
	// If write of batch fails with retryable error (connection errors and HTTP code >= 429),
	// Batch retry time is calculated based on #of attempts.
	// If writes continues failing and # of attempts reaches maximum or total retry time reaches maxRetryTime,
	// batch is discarded.
	return
}

func (w *Service) HandleWrite(ctx context.Context, batch *Batch) error {
	_ = "STUB: not implemented"
	return nil
}

// Discard batches at beginning of retryQueue that have already expired

// Can we write? In case of retryable error we must wait a bit

//store actual batch to retry queue

// write batch

// store new batch (not taken from queue)

// Non-retryable errors
const (
	errStringHintedHandoffNotEmpty = "hinted handoff queue not empty"
	errStringPartialWrite          = "partial write"
	errStringPointsBeyondRP        = "points beyond retention policy"
	errStringUnableToParse         = "unable to parse"
)

func isIgnorableError(error *http2.Error) bool {
	_ = "STUB: not implemented"
	// This "error" is an informational message about the state of the
	// InfluxDB cluster.
	return false
}

// Points beyond retention policy is returned when points are immediately
// discarded for being older than the retention policy.  Usually this not
// a cause for concern, and we don't want to retry.

// Other partial write errors, such as "field type conflict", are not
// correctable at this point and so the point is dropped instead of
// retrying.

// This error indicates an error in line protocol
// serialization, retries would not be successful.

// computeRetryDelay calculates retry delay.
// Retry delay is calculated as random value within the interval
// [retry_interval * exponential_base^(attempts) and retry_interval * exponential_base^(attempts+1)]
func (w *Service) computeRetryDelay(attempts uint) uint { _ = "STUB: not implemented"; return 0 }

//check overflows

// pow computes x**y
func pow(x, y uint) uint { _ = "STUB: not implemented"; return 0 }

// WriteBatch performs actual writing via HTTP service
func (w *Service) WriteBatch(ctx context.Context, batch *Batch) *http2.Error {
	_ = "STUB: not implemented"
	return nil
}

// Flush sends batches from retry queue immediately, without retrying
func (w *Service) Flush() { _ = "STUB: not implemented"; return }

// pointWithDefaultTags encapsulates Point with default tags
type pointWithDefaultTags struct {
	point       *write.Point
	defaultTags map[string]string
}

// Name returns the name of measurement of a point.
func (p *pointWithDefaultTags) Name() string { _ = "STUB: not implemented"; return "" }

// Time is the timestamp of a Point.
func (p *pointWithDefaultTags) Time() time.Time {
	_ = "STUB: not implemented"
	return *

	// FieldList returns a slice containing the fields of a Point.
	new(time.Time)
}

func (p *pointWithDefaultTags) FieldList() []*lp.Field { _ = "STUB: not implemented"; return nil }

// TagList returns tags from point along with default tags
// If point of tag can override default tag
func (p *pointWithDefaultTags) TagList() []*lp.Tag { _ = "STUB: not implemented"; return nil }

func existTag(tags []*lp.Tag, key string) bool { _ = "STUB: not implemented"; return false }

// EncodePoints creates line protocol string from points
func (w *Service) EncodePoints(points ...*write.Point) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// pointToEncode determines whether default tags should be applied
// and returns point with default tags instead of point
func (w *Service) pointToEncode(point *write.Point) lp.Metric {
	_ = "STUB: not implemented"
	return *new(lp.Metric)
}

// WriteURL returns current write URL
func (w *Service) WriteURL() string { _ = "STUB: not implemented"; return "" }

func precisionToString(precision time.Duration) string { _ = "STUB: not implemented"; return "" }
