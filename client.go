// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

// Package influxdb2 provides API for using InfluxDB client in Go.
// It's intended to use with InfluxDB 2 server. WriteAPI, QueryAPI and Health work also with InfluxDB 1.8
package influxdb2

import (
	"context"
	httpnet "net/http"
	"sync"

	"github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/influxdata/influxdb-client-go/v2/api/http"
	"github.com/influxdata/influxdb-client-go/v2/domain"
)

// Client provides API to communicate with InfluxDBServer.
// There two APIs for writing, WriteAPI and WriteAPIBlocking.
// WriteAPI provides asynchronous, non-blocking, methods for writing time series data.
// WriteAPIBlocking provides blocking methods for writing time series data.
type Client interface {
	// Setup sends request to initialise new InfluxDB server with user, org and bucket, and data retention period
	// and returns details about newly created entities along with the authorization object.
	// Retention period of zero will result to infinite retention.
	Setup(ctx context.Context, username, password, org, bucket string, retentionPeriodHours int) (*domain.OnboardingResponse, error)
	// SetupWithToken sends request to initialise new InfluxDB server with user, org and bucket, data retention period and token
	// and returns details about newly created entities along with the authorization object.
	// Retention period of zero will result to infinite retention.
	SetupWithToken(ctx context.Context, username, password, org, bucket string, retentionPeriodHours int, token string) (*domain.OnboardingResponse, error)
	// Ready returns InfluxDB uptime info of server. It doesn't validate authentication params.
	Ready(ctx context.Context) (*domain.Ready, error)
	// Health returns an InfluxDB server health check result. Read the HealthCheck.Status field to get server status.
	// Health doesn't validate authentication params.
	Health(ctx context.Context) (*domain.HealthCheck, error)
	// Ping validates whether InfluxDB server is running. It doesn't validate authentication params.
	Ping(ctx context.Context) (bool, error)
	// Close ensures all ongoing asynchronous write clients finish.
	// Also closes all idle connections, in case of HTTP client was created internally.
	Close()
	// Options returns the options associated with client
	Options() *Options
	// ServerURL returns the url of the server url client talks to
	ServerURL() string
	// HTTPService returns underlying HTTP service object used by client
	HTTPService() http.Service
	// WriteAPI returns the asynchronous, non-blocking, Write client.
	// Ensures using a single WriteAPI instance for each org/bucket pair.
	WriteAPI(org, bucket string) api.WriteAPI
	// WriteAPIBlocking returns the synchronous, blocking, Write client.
	// Ensures using a single WriteAPIBlocking instance for each org/bucket pair.
	WriteAPIBlocking(org, bucket string) api.WriteAPIBlocking
	// QueryAPI returns Query client.
	// Ensures using a single QueryAPI instance each org.
	QueryAPI(org string) api.QueryAPI
	// AuthorizationsAPI returns Authorizations API client.
	AuthorizationsAPI() api.AuthorizationsAPI
	// OrganizationsAPI returns Organizations API client
	OrganizationsAPI() api.OrganizationsAPI
	// UsersAPI returns Users API client.
	UsersAPI() api.UsersAPI
	// DeleteAPI returns Delete API client
	DeleteAPI() api.DeleteAPI
	// BucketsAPI returns Buckets API client
	BucketsAPI() api.BucketsAPI
	// LabelsAPI returns Labels API client
	LabelsAPI() api.LabelsAPI
	// TasksAPI returns Tasks API client
	TasksAPI() api.TasksAPI

	APIClient() *domain.Client
}

// clientImpl implements Client interface
type clientImpl struct {
	serverURL     string
	options       *Options
	writeAPIs     map[string]api.WriteAPI
	syncWriteAPIs map[string]api.WriteAPIBlocking
	lock          sync.Mutex
	httpService   http.Service
	apiClient     *domain.Client
	authAPI       api.AuthorizationsAPI
	orgAPI        api.OrganizationsAPI
	usersAPI      api.UsersAPI
	deleteAPI     api.DeleteAPI
	bucketsAPI    api.BucketsAPI
	labelsAPI     api.LabelsAPI
	tasksAPI      api.TasksAPI
}

type clientDoer struct {
	service http.Service
}

// NewClient creates Client for connecting to given serverURL with provided authentication token, with the default options.
// serverURL is the InfluxDB server base URL, e.g. http://localhost:8086,
// authToken is an authentication token. It can be empty in case of connecting to newly installed InfluxDB server, which has not been set up yet.
// In such case, calling Setup() will set the authentication token.
func NewClient(serverURL string, authToken string) Client {
	_ = "STUB: not implemented"
	return *new(Client)
}

// NewClientWithOptions creates Client for connecting to given serverURL with provided authentication token
// and configured with custom Options.
// serverURL is the InfluxDB server base URL, e.g. http://localhost:8086,
// authToken is an authentication token. It can be empty in case of connecting to newly installed InfluxDB server, which has not been set up yet.
// In such case, calling Setup() will set authentication token
func NewClientWithOptions(serverURL string, authToken string, options *Options) Client {
	_ = "STUB: not implemented"
	return *new(Client)
}

// For subsequent path parts concatenation, url has to end with '/'

func (c *clientImpl) APIClient() *domain.Client { _ = "STUB: not implemented"; return nil }

func (c *clientImpl) Options() *Options { _ = "STUB: not implemented"; return nil }

func (c *clientImpl) ServerURL() string { _ = "STUB: not implemented"; return "" }

func (c *clientImpl) HTTPService() http.Service {
	_ = "STUB: not implemented"
	return *new(http.Service)
}

func (c *clientDoer) Do(req *httpnet.Request) (*httpnet.Response, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *clientImpl) Ready(ctx context.Context) (*domain.Ready, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *clientImpl) Setup(ctx context.Context, username, password, org, bucket string, retentionPeriodHours int) (*domain.OnboardingResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *clientImpl) SetupWithToken(ctx context.Context, username, password, org, bucket string, retentionPeriodHours int, token string) (*domain.OnboardingResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *clientImpl) Health(ctx context.Context) (*domain.HealthCheck, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *clientImpl) Ping(ctx context.Context) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func createKey(org, bucket string) string { _ = "STUB: not implemented"; return "" }

func (c *clientImpl) WriteAPI(org, bucket string) api.WriteAPI {
	_ = "STUB: not implemented"
	return *new(api.WriteAPI)
}

func (c *clientImpl) WriteAPIBlocking(org, bucket string) api.WriteAPIBlocking {
	_ = "STUB: not implemented"
	return *new(api.WriteAPIBlocking)
}

func (c *clientImpl) Close() { _ = "STUB: not implemented"; return }

func (c *clientImpl) QueryAPI(org string) api.QueryAPI {
	_ = "STUB: not implemented"
	return *new(api.QueryAPI)
}

func (c *clientImpl) AuthorizationsAPI() api.AuthorizationsAPI {
	_ = "STUB: not implemented"
	return *new(api.AuthorizationsAPI)
}

func (c *clientImpl) OrganizationsAPI() api.OrganizationsAPI {
	_ = "STUB: not implemented"
	return *new(api.OrganizationsAPI)
}

func (c *clientImpl) UsersAPI() api.UsersAPI { _ = "STUB: not implemented"; return *new(api.UsersAPI) }

func (c *clientImpl) DeleteAPI() api.DeleteAPI {
	_ = "STUB: not implemented"
	return *new(api.DeleteAPI)
}

func (c *clientImpl) BucketsAPI() api.BucketsAPI {
	_ = "STUB: not implemented"
	return *new(api.BucketsAPI)
}

func (c *clientImpl) LabelsAPI() api.LabelsAPI {
	_ = "STUB: not implemented"
	return *new(api.LabelsAPI)
}

func (c *clientImpl) TasksAPI() api.TasksAPI { _ = "STUB: not implemented"; return *new(api.TasksAPI) }
