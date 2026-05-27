// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

// Package log provides internal logging infrastructure
package log

// Debugf writes formatted debug message to the Logger instance
func Debugf(format string, v ...interface{}) { _ = "STUB: not implemented"; return }

// Debug writes debug message message to the Logger instance
func Debug(msg string) { _ = "STUB: not implemented"; return }

// Infof writes formatted info message to the Logger instance
func Infof(format string, v ...interface{}) { _ = "STUB: not implemented"; return }

// Info writes info message message to the Logger instance
func Info(msg string) { _ = "STUB: not implemented"; return }

// Warnf writes formatted warning message to the Logger instance
func Warnf(format string, v ...interface{}) { _ = "STUB: not implemented"; return }

// Warn writes warning message message to the Logger instance
func Warn(msg string) { _ = "STUB: not implemented"; return }

// Errorf writes formatted error message to the Logger instance
func Errorf(format string, v ...interface{}) { _ = "STUB: not implemented"; return }

// Error writes error message message to the Logger instance
func Error(msg string) { _ = "STUB: not implemented"; return }

// Level retrieves current logging level form the Logger instance
func Level() uint { _ = "STUB: not implemented"; return 0 }
