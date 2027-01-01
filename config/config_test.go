//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package config_test

import (
	"fmt"
	"net/netip"
	"testing"

	"github.com/stretchr/testify/require"
	tomlconfig "github.com/tdrn-org/go-config-toml"
	"github.com/tdrn-org/go-geoip"
	"github.com/tdrn-org/go-geoip/config"
)

var defaultsData []byte = []byte(`
provider = "none"
`)

func TestConfig(t *testing.T) {
	// Load config
	cfg, err := tomlconfig.Load(&config.Config{}, "testdata/geoip.toml", defaultsData, true)
	require.NoError(t, err)

	// Create provider
	cacheResolver := func(cache string) (geoip.LocationCache, error) {
		return nil, fmt.Errorf("unknown cache %q", cache)
	}
	provider, err := cfg.NewProvider(cacheResolver)
	require.NoError(t, err)

	// Test provider
	location, err := provider.LookupLocation(t.Context(), netip.MustParseAddr("10.1.1.1"))
	require.NoError(t, err)
	require.True(t, location.IsNoLocation())

	// Close provider
	require.NoError(t, provider.Close())
}
