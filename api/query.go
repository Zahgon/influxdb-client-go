// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

package api

import (
	"context"
	"encoding/csv"
	"io"
	"reflect"
	"sync"

	http2 "github.com/influxdata/influxdb-client-go/v2/api/http"
	"github.com/influxdata/influxdb-client-go/v2/api/query"
	"github.com/influxdata/influxdb-client-go/v2/domain"
)

const (
	stringDatatype       = "string"
	doubleDatatype       = "double"
	boolDatatype         = "boolean"
	longDatatype         = "long"
	uLongDatatype        = "unsignedLong"
	durationDatatype     = "duration"
	base64BinaryDataType = "base64Binary"
	timeDatatypeRFC      = "dateTime:RFC3339"
	timeDatatypeRFCNano  = "dateTime:RFC3339Nano"
)

// QueryAPI provides methods for performing synchronously flux query against InfluxDB server.
//
// Flux query can contain reference to parameters, which must be passed via queryParams.
// it can be a struct or map. Param values can be only simple types or time.Time.
// The name of a struct field or a map key (must be a string) will be a param name.
// The name of the parameter represented by a struct field can be specified by JSON annotation:
//
//	type Condition struct {
//	    Start  time.Time  `json:"start"`
//	    Field  string     `json:"field"`
//	    Value  float64    `json:"value"`
//		}
//
//	 Parameters are then accessed via the Flux params object:
//
//	 query:= `from(bucket: "environment")
//			|> range(start: time(v: params.start))
//			|> filter(fn: (r) => r._measurement == "air")
//			|> filter(fn: (r) => r._field == params.field)
//			|> filter(fn: (r) => r._value > params.value)`
type QueryAPI interface {
	// QueryRaw executes flux query on the InfluxDB server and returns complete query result as a string with table annotations according to dialect
	QueryRaw(ctx context.Context, query string, dialect *domain.Dialect) (string, error)
	// QueryRawWithParams executes flux parametrized query on the InfluxDB server and returns complete query result as a string with table annotations according to dialect
	QueryRawWithParams(ctx context.Context, query string, dialect *domain.Dialect, params interface{}) (string, error)
	// Query executes flux query on the InfluxDB server and returns QueryTableResult which parses streamed response into structures representing flux table parts
	Query(ctx context.Context, query string) (*QueryTableResult, error)
	// QueryWithParams executes flux parametrized query  on the InfluxDB server and returns QueryTableResult which parses streamed response into structures representing flux table parts
	QueryWithParams(ctx context.Context, query string, params interface{}) (*QueryTableResult, error)
}

// NewQueryAPI returns new query client for querying buckets belonging to org
func NewQueryAPI(org string, service http2.Service) QueryAPI {
	_ = "STUB: not implemented"
	return *new(QueryAPI)
}

// QueryTableResult parses streamed flux query response into structures representing flux table parts
// Walking though the result is done by repeatedly calling Next() until returns false.
// Actual flux table info (columns with names, data types, etc) is returned by TableMetadata() method.
// Data are acquired by Record() method.
// Preliminary end can be caused by an error, so when Next() return false, check Err() for an error
type QueryTableResult struct {
	io.Closer
	csvReader     *csv.Reader
	tablePosition int
	tableChanged  bool
	table         *query.FluxTableMetadata
	record        *query.FluxRecord
	err           error
}

// NewQueryTableResult returns new QueryTableResult
func NewQueryTableResult(rawResponse io.ReadCloser) *QueryTableResult {
	_ = "STUB: not implemented"
	return nil
}

// queryAPI implements QueryAPI interface
type queryAPI struct {
	org         string
	httpService http2.Service
	url         string
	lock        sync.Mutex
}

// queryBody holds the body for an HTTP query request.
type queryBody struct {
	Dialect *domain.Dialect  `json:"dialect,omitempty"`
	Query   string           `json:"query"`
	Type    domain.QueryType `json:"type"`
	Params  interface{}      `json:"params,omitempty"`
}

func (q *queryAPI) QueryRaw(ctx context.Context, query string, dialect *domain.Dialect) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (q *queryAPI) QueryRawWithParams(ctx context.Context, query string, dialect *domain.Dialect, params interface{}) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// DefaultDialect return flux query Dialect with full annotations (datatype, group, default), header and comma char as a delimiter
func DefaultDialect() *domain.Dialect { _ = "STUB: not implemented"; return nil }

func (q *queryAPI) Query(ctx context.Context, query string) (*QueryTableResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (q *queryAPI) QueryWithParams(ctx context.Context, query string, params interface{}) (*QueryTableResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (q *queryAPI) queryURL() (string, error) { _ = "STUB: not implemented"; return "", nil }

// checkParamsType validates the value is struct with simple type fields
// or a map with key as string and value as a simple type
func checkParamsType(p interface{}) error { _ = "STUB: not implemented"; return nil }

// validParamType validates that t is primitive type or string or interface
func validParamType(t reflect.Type) bool { _ = "STUB: not implemented"; return false }

// TablePosition returns actual flux table position in the result, or -1 if no table was found yet
// Each new table is introduced by an annotation in csv
func (q *QueryTableResult) TablePosition() int { _ = "STUB: not implemented"; return 0 }

// TableMetadata returns actual flux table metadata
func (q *QueryTableResult) TableMetadata() *query.FluxTableMetadata {
	_ = "STUB: not implemented"

	// TableChanged returns true if last call of Next() found also new result table
	// Table information is available via TableMetadata method
	return nil
}

func (q *QueryTableResult) TableChanged() bool { _ = "STUB: not implemented"; return false }

// Record returns last parsed flux table data row
// Use Record methods to access value and row properties
func (q *QueryTableResult) Record() *query.FluxRecord { _ = "STUB: not implemented"; return nil }

type parsingState int

const (
	parsingStateNormal parsingState = iota
	parsingStateAnnotation
	parsingStateNameRow
	parsingStateError
)

// Next advances to next row in query result.
// During the first time it is called, Next creates also table metadata
// Actual parsed row is available through Record() function
// Returns false in case of end or an error, otherwise true
func (q *QueryTableResult) Next() bool {
	_ = "STUB: not implemented"

	// set closing query in case of preliminary return
	return false
}

// don't close query

// Err returns an error raised during flux query response parsing
func (q *QueryTableResult) Err() error {
	_ = "STUB: not implemented"

	// Close reads remaining data and closes underlying Closer
	return nil
}

func (q *QueryTableResult) Close() error { _ = "STUB: not implemented"; return nil }

// stringTernary returns a if not empty, otherwise b
func stringTernary(a, b string) string { _ = "STUB: not implemented"; return "" }

// toValues converts s into type by t
func toValue(s, t, name string) (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }
