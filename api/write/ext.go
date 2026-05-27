// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

package write

import (
	"strings"
	"time"
)

// Point extension methods for test

// PointToLineProtocolBuffer creates InfluxDB line protocol string from the Point, converting associated timestamp according to precision
// and write result to the string builder
func PointToLineProtocolBuffer(p *Point, sb *strings.Builder, precision time.Duration) {
	_ = "STUB: not implemented"
	return
}

// PointToLineProtocol creates InfluxDB line protocol string from the Point, converting associated timestamp according to precision
func PointToLineProtocol(p *Point, precision time.Duration) string {
	_ = "STUB: not implemented"
	return ""
}

func escapeKey(sb *strings.Builder, key string, escapeEqual bool) {
	_ = "STUB: not implemented"
	return
}

func escapeValue(sb *strings.Builder, value string) { _ = "STUB: not implemented"; return }
