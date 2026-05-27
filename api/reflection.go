package api

import (
	"reflect"
	"time"
)

// getFieldType extracts type of value
func getFieldType(v reflect.Value) reflect.Type {
	_ = "STUB: not implemented"
	return *new(reflect.Type)
}

// timeType is the exact type for the Time
var timeType = reflect.TypeOf(time.Time{})

// validFieldType validates that t is primitive type or string or interface
func validFieldType(t reflect.Type) bool { _ = "STUB: not implemented"; return false }
