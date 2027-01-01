//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package geoip_test

import (
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-geoip"
	"github.com/tdrn-org/go-geoip/maxmind"
	"github.com/tdrn-org/go-geoip/maxminddb"
	maxmindgeoip "github.com/tdrn-org/go-maxmind-geoip"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/cassette"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/recorder"
)

func TestMaxMindDB(t *testing.T) {
	config := newMaxMindDBConfig(t)
	provider, err := maxminddb.New(config)
	require.NoError(t, err)
	testProvider(t, provider, netip.MustParseAddr(maxminddbTestAddress))
	require.NoError(t, provider.Close())
}

const maxminddbTestAddress string = "127.0.0.1"
const maxminddbTestLat float64 = 1.2
const maxminddbTestLon float64 = -3.4
const maxminddbTestCityEN string = "Test city"
const maxminddbTestCityDE string = "Test Stadt"
const maxminddbTestCountryEN string = "Test country"
const maxminddbTestCountryDE string = "Test Land"
const maxminddbTestCountryCode string = "tc"

func newMaxMindDBConfig(t *testing.T) maxminddb.Config {
	dir := t.TempDir()
	file, err := os.Create(filepath.Join(dir, "test.mmdb"))
	require.NoError(t, err)
	defer file.Close()
	addrs := []netip.Addr{
		netip.MustParseAddr(maxminddbTestAddress),
		netip.IPv6Loopback(),
	}
	writer, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            "test",
		IncludeReservedNetworks: true,
	})
	require.NoError(t, err)
	for _, addr := range addrs {
		var cidrSuffix string
		if addr.Is4() {
			cidrSuffix = "/24"
		} else {
			cidrSuffix = "/128"
		}
		_, network, err := net.ParseCIDR(addr.String() + cidrSuffix)
		require.NoError(t, err)
		record := mmdbtype.Map{
			"location": mmdbtype.Map{
				"latitude":  mmdbtype.Float64(maxminddbTestLat),
				"longitude": mmdbtype.Float64(maxminddbTestLon),
			},
			"city": mmdbtype.Map{
				"names": mmdbtype.Map{
					"en": mmdbtype.String(maxminddbTestCityEN),
					"de": mmdbtype.String(maxminddbTestCityDE),
				},
			},
			"country": mmdbtype.Map{
				"names": mmdbtype.Map{
					"en": mmdbtype.String(maxminddbTestCountryEN),
					"de": mmdbtype.String(maxminddbTestCountryDE),
				},
				"iso_code": mmdbtype.String(maxminddbTestCountryCode),
			},
		}
		writer.Insert(network, record)
	}
	_, err = writer.WriteTo(file)
	require.NoError(t, err)
	return &maxminddb.StaticConfig{File: file.Name()}
}

func TestMaxMind(t *testing.T) {
	config := newMaxMindConfig(t)
	provider, err := maxmind.New(config)
	require.NoError(t, err)
	testProvider(t, provider, netip.MustParseAddr("8.8.8.8"))
	require.NoError(t, provider.Close())
}

func newMaxMindConfig(t *testing.T) maxmind.Config {
	// Enable HTTP recording
	maskedAPIKey := "dGVzdDp0ZXN0"
	maskAuthorizationHeader := func(i *cassette.Interaction) error {
		i.Request.Headers["Authorization"] = []string{"Basic " + maskedAPIKey}
		return nil
	}
	vcr, err := recorder.New(filepath.Join("maxmind", "testdata", strings.ReplaceAll(t.Name(), "/", "_")), recorder.WithHook(maskAuthorizationHeader, recorder.AfterCaptureHook))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, vcr.Stop())
	})
	username := "test"
	password := "test"
	if vcr.IsRecording() {
		username = os.Getenv("ACCOUNT_ID")
		password = os.Getenv("LICENSE_KEY")
	}
	config := &maxmind.StaticConfig{
		URL:        maxmindgeoip.GeoLiteEndpointURL,
		Username:   username,
		Password:   password,
		HttpClient: vcr.GetDefaultClient(),
	}
	return config
}

func testProvider(t *testing.T, provider geoip.Provider, addrs ...netip.Addr) {
	providerName := provider.GetProviderName()
	require.NotEmpty(t, providerName.String())

	// Test known addresses
	for _, addr := range addrs {
		location, err := provider.LookupLocation(t.Context(), addr)
		require.NoError(t, err)
		require.False(t, location.IsNoLocation())
	}

	// Test invalid or unknown address
	location, err := provider.LookupLocation(t.Context(), netip.MustParseAddr("2001:db8::1"))
	require.NoError(t, err)
	require.True(t, location.IsNoLocation())
}
