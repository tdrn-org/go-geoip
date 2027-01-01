//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package maxmind

import (
	"net/http"
	"net/url"
)

// Config interface for configuring the MaxMind Web Service provider.
type Config interface {
	// GetURL gets the Web Service URL to use.
	GetURL() (*url.URL, error)
	// GetUsername gets the user name to use for authentication.
	GetUsername() (string, error)
	// GetPassword gets the password to use for authentication.
	GetPassword() (string, error)
	// GetHttpClient gets the [http.Client] to use for accessing
	// the Web Service. If nil, [http.DefaultClient] is used.
	GetHttpClient() (*http.Client, error)
}

// StaticConfig implements [Config] via static attributes.
type StaticConfig struct {
	// See [Config.GetURL]
	URL *url.URL
	// See [Config.GetUsername]
	Username string
	// See [Config.GetPassword]
	Password string
	// See [Config.GetHttpClient]
	HttpClient *http.Client
}

// See [Config.GetURL]
func (c *StaticConfig) GetURL() (*url.URL, error) {
	return c.URL, nil
}

// See [Config.GetUsername]
func (c *StaticConfig) GetUsername() (string, error) {
	return c.Username, nil
}

// See [Config.GetPassword]
func (c *StaticConfig) GetPassword() (string, error) {
	return c.Password, nil
}

// See [Config.GetHttpClient]
func (c *StaticConfig) GetHttpClient() (*http.Client, error) {
	return c.HttpClient, nil
}
