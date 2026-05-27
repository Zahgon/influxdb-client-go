// Copyright 2020-2021 InfluxData, Inc. All rights reserved.
// Use of this source code is governed by MIT
// license that can be found in the LICENSE file.

package api

import (
	"context"
	nethttp "net/http"
	"sync"

	"github.com/influxdata/influxdb-client-go/v2/api/http"
	"github.com/influxdata/influxdb-client-go/v2/domain"
)

// UsersAPI provides methods for managing users in a InfluxDB server
type UsersAPI interface {
	// GetUsers returns all users
	GetUsers(ctx context.Context) (*[]domain.User, error)
	// FindUserByID returns user with userID
	FindUserByID(ctx context.Context, userID string) (*domain.User, error)
	// FindUserByName returns user with name userName
	FindUserByName(ctx context.Context, userName string) (*domain.User, error)
	// CreateUser creates new user
	CreateUser(ctx context.Context, user *domain.User) (*domain.User, error)
	// CreateUserWithName creates new user with userName
	CreateUserWithName(ctx context.Context, userName string) (*domain.User, error)
	// UpdateUser updates user
	UpdateUser(ctx context.Context, user *domain.User) (*domain.User, error)
	// UpdateUserPassword sets password for a user
	UpdateUserPassword(ctx context.Context, user *domain.User, password string) error
	// UpdateUserPasswordWithID sets password for a user with userID
	UpdateUserPasswordWithID(ctx context.Context, userID string, password string) error
	// DeleteUserWithID deletes an user with userID
	DeleteUserWithID(ctx context.Context, userID string) error
	// DeleteUser deletes an user
	DeleteUser(ctx context.Context, user *domain.User) error
	// Me returns actual user
	Me(ctx context.Context) (*domain.User, error)
	// MeUpdatePassword set password of actual user
	MeUpdatePassword(ctx context.Context, oldPassword, newPassword string) error
	// SignIn exchanges username and password credentials to establish an authenticated session with the InfluxDB server. The Client's authentication token is then ignored, it can be empty.
	SignIn(ctx context.Context, username, password string) error
	// SignOut signs out previously signed-in user
	SignOut(ctx context.Context) error
}

// usersAPI implements UsersAPI
type usersAPI struct {
	apiClient       *domain.Client
	httpService     http.Service
	httpClient      *nethttp.Client
	deleteCookieJar bool
	lock            sync.Mutex
}

// NewUsersAPI creates new instance of UsersAPI
func NewUsersAPI(apiClient *domain.Client, httpService http.Service, httpClient *nethttp.Client) UsersAPI {
	_ = "STUB: not implemented"
	return *new(UsersAPI)
}

func (u *usersAPI) GetUsers(ctx context.Context) (*[]domain.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *usersAPI) FindUserByID(ctx context.Context, userID string) (*domain.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *usersAPI) FindUserByName(ctx context.Context, userName string) (*domain.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *usersAPI) CreateUserWithName(ctx context.Context, userName string) (*domain.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *usersAPI) CreateUser(ctx context.Context, user *domain.User) (*domain.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *usersAPI) UpdateUser(ctx context.Context, user *domain.User) (*domain.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *usersAPI) UpdateUserPassword(ctx context.Context, user *domain.User, password string) error {
	_ = "STUB: not implemented"
	return nil
}

func (u *usersAPI) UpdateUserPasswordWithID(ctx context.Context, userID string, password string) error {
	_ = "STUB: not implemented"
	return nil
}

func (u *usersAPI) DeleteUser(ctx context.Context, user *domain.User) error {
	_ = "STUB: not implemented"
	return nil
}

func (u *usersAPI) DeleteUserWithID(ctx context.Context, userID string) error {
	_ = "STUB: not implemented"
	return nil
}

func (u *usersAPI) Me(ctx context.Context) (*domain.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *usersAPI) MeUpdatePassword(ctx context.Context, oldPassword, newPassword string) error {
	_ = "STUB: not implemented"
	return nil
}

func (u *usersAPI) SignIn(ctx context.Context, username, password string) error {
	_ = "STUB: not implemented"
	return nil
}

func (u *usersAPI) SignOut(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func userResponseToUser(ur *domain.UserResponse) *domain.User {
	_ = "STUB: not implemented"
	return nil
}

func userResponseStatusToUserStatus(urs *domain.UserResponseStatus) *domain.UserStatus {
	_ = "STUB: not implemented"
	return nil
}

func userResponsesToUsers(urs *[]domain.UserResponse) *[]domain.User {
	_ = "STUB: not implemented"
	return nil
}
