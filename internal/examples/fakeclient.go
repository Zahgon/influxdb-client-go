// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

// Package examples contains fake client with the same interface as real client to overcome import-cycle problem
// to allow real E2E examples for apis in this package
package examples

import (
	"context"

	"github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/influxdata/influxdb-client-go/v2/domain"
)

// Options is fake options to satisfy Client interface
type Options struct {
}

// SetBatchSize to emulate fake options
func (o *Options) SetBatchSize(_ uint) *Options {
	_ = "STUB: not implemented"

	// FakeClient emulates Client for allowing using client in api examples
	return nil
}

type FakeClient struct {
}

// NewClient returns new FakeClient
func NewClient(_ string, _ string) *FakeClient { _ = "STUB: not implemented"; return nil }

// Options returns nil
func (c *FakeClient) Options() *Options {
	_ = "STUB: not implemented"

	// ServerURL returns empty server URL
	return nil
}

func (c *FakeClient) ServerURL() string {
	_ = "STUB: not implemented"

	// Ready does nothing
	return ""
}

func (c *FakeClient) Ready(_ context.Context) (bool, error) {
	_ = "STUB: not implemented"

	// Setup does nothing
	return false, nil
}

func (c *FakeClient) Setup(_ context.Context, _, _, _, _ string, _ int) (*domain.OnboardingResponse, error) {
	_ = "STUB: not implemented"

	// Health does nothing
	return nil, nil
}

func (c *FakeClient) Health(_ context.Context) (*domain.HealthCheck, error) {
	_ = "STUB: not implemented"

	// WriteAPI does nothing
	return nil, nil
}

func (c *FakeClient) WriteAPI(_, _ string) api.WriteAPI {
	_ = "STUB: not implemented"

	// WriteAPIBlocking does nothing
	return *new(api.WriteAPI)
}

func (c *FakeClient) WriteAPIBlocking(_, _ string) api.WriteAPIBlocking {
	_ = "STUB: not implemented"

	// Close does nothing
	return *new(api.WriteAPIBlocking)
}

func (c *FakeClient) Close() {
	_ = "STUB: not implemented"

	// QueryAPI returns nil
	return
}

func (c *FakeClient) QueryAPI(_ string) api.QueryAPI {
	_ = "STUB: not implemented"

	// AuthorizationsAPI returns nil
	return *new(api.QueryAPI)
}

func (c *FakeClient) AuthorizationsAPI() api.AuthorizationsAPI {
	_ = "STUB: not implemented"

	// OrganizationsAPI returns nil
	return *new(api.AuthorizationsAPI)
}

func (c *FakeClient) OrganizationsAPI() api.OrganizationsAPI {
	_ = "STUB: not implemented"

	// UsersAPI returns nil
	return *new(api.OrganizationsAPI)
}

func (c *FakeClient) UsersAPI() api.UsersAPI {
	_ = "STUB: not implemented"

	// DeleteAPI returns nil
	return *new(api.UsersAPI)
}

func (c *FakeClient) DeleteAPI() api.DeleteAPI {
	_ = "STUB: not implemented"

	// BucketsAPI returns nil
	return *new(api.DeleteAPI)
}

func (c *FakeClient) BucketsAPI() api.BucketsAPI {
	_ = "STUB: not implemented"

	// LabelsAPI returns nil
	return *new(api.BucketsAPI)
}

func (c *FakeClient) LabelsAPI() api.LabelsAPI {
	_ = "STUB: not implemented"

	// TasksAPI returns nil
	return *new(api.LabelsAPI)
}

func (c *FakeClient) TasksAPI() api.TasksAPI { _ = "STUB: not implemented"; return *new(api.TasksAPI) }
