// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

// Package query defined types for representing flux query result
package query

import (
	"time"
)

// FluxTableMetadata holds flux query result table information represented by collection of columns.
// Each new table is introduced by annotations
type FluxTableMetadata struct {
	position int
	columns  []*FluxColumn
}

// FluxColumn holds flux query table column properties
type FluxColumn struct {
	index        int
	name         string
	dataType     string
	group        bool
	defaultValue string
}

// FluxRecord represents row in the flux query result table
type FluxRecord struct {
	table  int
	values map[string]interface{}
}

// NewFluxTableMetadata creates FluxTableMetadata for the table on position
func NewFluxTableMetadata(position int) *FluxTableMetadata { _ = "STUB: not implemented"; return nil }

// NewFluxTableMetadataFull creates FluxTableMetadata
func NewFluxTableMetadataFull(position int, columns []*FluxColumn) *FluxTableMetadata {
	_ = "STUB: not implemented"
	return nil
}

// Position returns position of the table in the flux query result
func (f *FluxTableMetadata) Position() int {
	_ = "STUB: not implemented"

	// Columns returns slice of flux query result table
	return 0
}

func (f *FluxTableMetadata) Columns() []*FluxColumn {
	_ = "STUB: not implemented"

	// AddColumn adds column definition to table metadata
	return nil
}

func (f *FluxTableMetadata) AddColumn(column *FluxColumn) *FluxTableMetadata {
	_ = "STUB: not implemented"
	return nil
}

// Column returns flux table column by index.
// Returns nil if index is out of the bounds.
func (f *FluxTableMetadata) Column(index int) *FluxColumn { _ = "STUB: not implemented"; return nil }

// String returns FluxTableMetadata string dump
func (f *FluxTableMetadata) String() string { _ = "STUB: not implemented"; return "" }

// NewFluxColumn creates FluxColumn for position
func NewFluxColumn(index int) *FluxColumn { _ = "STUB: not implemented"; return nil }

// NewFluxColumnFull creates FluxColumn
func NewFluxColumnFull(dataType string, defaultValue string, name string, group bool, index int) *FluxColumn {
	_ = "STUB: not implemented"
	return nil
}

// SetDefaultValue sets default value for the column
func (f *FluxColumn) SetDefaultValue(defaultValue string) { _ = "STUB: not implemented"; return }

// SetGroup set group flag for the column
func (f *FluxColumn) SetGroup(group bool) {
	_ = "STUB: not implemented"

	// SetDataType sets data type for the column
	return
}

func (f *FluxColumn) SetDataType(dataType string) { _ = "STUB: not implemented"; return }

// SetName sets name of the column
func (f *FluxColumn) SetName(name string) {
	_ = "STUB: not implemented"

	// DefaultValue returns default value of the column
	return
}

func (f *FluxColumn) DefaultValue() string { _ = "STUB: not implemented"; return "" }

// IsGroup return true if the column is grouping column
func (f *FluxColumn) IsGroup() bool {
	_ = "STUB: not implemented"

	// DataType returns data type of the column
	return false
}

func (f *FluxColumn) DataType() string {
	_ = "STUB: not implemented"

	// Name returns name of the column
	return ""
}

func (f *FluxColumn) Name() string {
	_ = "STUB: not implemented"

	// Index returns index of the column
	return ""
}

func (f *FluxColumn) Index() int {
	_ = "STUB: not implemented"

	// String returns FluxColumn string dump
	return 0
}

func (f *FluxColumn) String() string { _ = "STUB: not implemented"; return "" }

// NewFluxRecord returns new record for the table with values
func NewFluxRecord(table int, values map[string]interface{}) *FluxRecord {
	_ = "STUB: not implemented"
	return nil
}

// Table returns value of the table column
// It returns zero if the table column is not found
func (r *FluxRecord) Table() int { _ = "STUB: not implemented"; return 0 }

// Start returns the inclusive lower time bound of all records in the current table.
// Returns empty time.Time if there is no column "_start".
func (r *FluxRecord) Start() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

// Stop returns the exclusive upper time bound of all records in the current table.
// Returns empty time.Time if there is no column "_stop".
func (r *FluxRecord) Stop() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

// Time returns the time of the record.
// Returns empty time.Time if there is no column "_time".
func (r *FluxRecord) Time() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

// Value returns the default _value column value or nil if not present
func (r *FluxRecord) Value() interface{} { _ = "STUB: not implemented"; return nil }

// Field returns the field name.
// Returns empty string if there is no column "_field".
func (r *FluxRecord) Field() string { _ = "STUB: not implemented"; return "" }

// Result returns the value of the _result column, which represents result name.
// Returns empty string if there is no column "result".
func (r *FluxRecord) Result() string { _ = "STUB: not implemented"; return "" }

// Measurement returns the measurement name of the record
// Returns empty string if there is no column "_measurement".
func (r *FluxRecord) Measurement() string { _ = "STUB: not implemented"; return "" }

// Values returns map of the values where key is the column name
func (r *FluxRecord) Values() map[string]interface{} {
	_ = "STUB: not implemented"

	// ValueByKey returns value for given column key for the record or nil of result has no value the column key
	return nil
}

func (r *FluxRecord) ValueByKey(key string) interface{} { _ = "STUB: not implemented"; return nil }

// String returns FluxRecord string dump
func (r *FluxRecord) String() string { _ = "STUB: not implemented"; return "" }

// timeValue returns time.Time value from values map according to the key
// Empty time.Time value is returned if key is not found
func timeValue(values map[string]interface{}, key string) time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

// stringValue returns string value from values map according to the key
// Empty string is returned if key is not found
func stringValue(values map[string]interface{}, key string) string {
	_ = "STUB: not implemented"
	return ""
}

// intValue returns int64 value from values map according to the key
// Zero value is returned if key is not found
func intValue(values map[string]interface{}, key string) int64 { _ = "STUB: not implemented"; return 0 }
