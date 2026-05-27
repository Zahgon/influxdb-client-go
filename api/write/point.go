// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

// Package write provides the Point struct
package write

import (
	"time"

	lp "github.com/influxdata/line-protocol"
)

// Point is represents InfluxDB time series point, holding tags and fields
type Point struct {
	measurement string
	tags        []*lp.Tag
	fields      []*lp.Field
	timestamp   time.Time
}

// TagList returns a slice containing tags of a Point.
func (m *Point) TagList() []*lp.Tag {
	_ = "STUB: not implemented"

	// FieldList returns a slice containing the fields of a Point.
	return nil
}

func (m *Point) FieldList() []*lp.Field {
	_ = "STUB: not implemented"

	// SetTime set timestamp for a Point.
	return nil
}

func (m *Point) SetTime(timestamp time.Time) *Point { _ = "STUB: not implemented"; return nil }

// Time is the timestamp of a Point.
func (m *Point) Time() time.Time {
	_ = "STUB: not implemented"

	// SortTags orders the tags of a point alphanumerically by key.
	// This is just here as a helper, to make it easy to keep tags sorted if you are creating a Point manually.
	return *new(time.Time)
}

func (m *Point) SortTags() *Point { _ = "STUB: not implemented"; return nil }

// SortFields orders the fields of a point alphanumerically by key.
func (m *Point) SortFields() *Point { _ = "STUB: not implemented"; return nil }

// AddTag adds a tag to a point.
func (m *Point) AddTag(k, v string) *Point { _ = "STUB: not implemented"; return nil }

// AddField adds a field to a point.
func (m *Point) AddField(k string, v interface{}) *Point { _ = "STUB: not implemented"; return nil }

// Name returns the name of measurement of a point.
func (m *Point) Name() string { _ = "STUB: not implemented"; return "" }

// NewPointWithMeasurement creates a empty Point
// Use AddTag and AddField to fill point with data
func NewPointWithMeasurement(measurement string) *Point { _ = "STUB: not implemented"; return nil }

// NewPoint creates a Point from measurement name, tags, fields and a timestamp.
func NewPoint(
	measurement string,
	tags map[string]string,
	fields map[string]interface{},
	ts time.Time,
) *Point {
	_ = "STUB: not implemented"
	return nil
}

// convertField converts any primitive type to types supported by line protocol
func convertField(v interface{}) interface{} { _ = "STUB: not implemented"; return nil }
