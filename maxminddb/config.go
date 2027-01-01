//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package maxminddb

// Config interface for configuring the MaxMindDB provider.
type Config interface {
	// GetFile gets the MaxMind DB file to read from.
	GetFile() (string, error)
}

// StaticConfig implements [Config] via static attributes.
type StaticConfig struct {
	// See [Config.GetFile]
	File string
}

// See [Config.GetFile]
func (c *StaticConfig) GetFile() (string, error) {
	return c.File, nil
}
