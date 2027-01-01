//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

// Package config provides types and functions for a fast and easy
// setup of a GeoIP provider.
package config

import (
	"fmt"

	config "github.com/tdrn-org/go-config-toml"
	"github.com/tdrn-org/go-geoip"
	"github.com/tdrn-org/go-geoip/maxmind"
	"github.com/tdrn-org/go-geoip/maxminddb"
	"github.com/tdrn-org/go-geoip/none"
)

// Config defines the GeoIP provider to use as well as the provider
// specific options. In addition a cache as well as a static mapping
// table can be defined. The latter is used to map private/reserved
// addresses to public ones.
type Config struct {
	// Provider defines the GeoIP provider to use.
	Provider Provider `toml:"provider"`
	// Cache defines the named cache to use. If empty, caching is disabled.
	Cache string `toml:"cache"`
	// Mapping defines mappings from networks to hosts to resolve
	// private/reserved addresses via their public representative.
	Mapping map[config.NetworkSpec]config.AddrSpec `toml:"mapping"`
	// MaxMindDB defines the options for the MaxMind DB provider.
	MaxMindDB struct {
		// File defines the DB file to use.
		File string `toml:"file"`
	} `toml:"maxminddb"`
	// MaxMind defines the options for the MaxMind Web Service provider.
	MaxMind struct {
		// URL defines the API url to use.
		URL config.URLSpec `toml:"url"`
		// Username defines the user name to use for authentication.
		Username string `toml:"username"`
		// Password defines the password to use for authentication.
		Password string `toml:"password"`
	} `toml:"maxmind"`
}

// NewProvider creates a new [geoip.Provider] for this [Config].
func (cfg *Config) NewProvider(cacheResolver func(cache string) (geoip.LocationCache, error)) (geoip.Provider, error) {
	var provider geoip.Provider
	var err error
	switch cfg.Provider {
	case Provider(none.ProviderName):
		provider = none.New()
	case Provider(maxminddb.ProviderName):
		provider, err = maxminddb.New(&maxminddb.StaticConfig{File: cfg.MaxMindDB.File})
	case Provider(maxmind.ProviderName):
		provider, err = maxmind.New(&maxmind.StaticConfig{URL: cfg.MaxMind.URL.URL, Username: cfg.MaxMind.Username, Password: cfg.MaxMind.Password})
	default:
		err = fmt.Errorf("unrecognized GeoIP provider: %s", cfg.Provider)
	}
	if err != nil {
		return nil, err
	}
	if cfg.Cache != "" {
		cache, err := cacheResolver(cfg.Cache)
		if err != nil {
			defer provider.Close()
			return nil, err
		}
		provider = geoip.NewCachingProvider(provider, cache)
	}
	mapping := make(geoip.NetworkMapping)
	for network, host := range cfg.Mapping {
		mapping[network.Prefix] = host.Addr
	}
	provider = geoip.NewMappingProvider(provider, mapping)
	return provider, nil
}

// Provider defines the configurable providers.
type Provider geoip.ProviderName

var providerMarshalMap map[Provider]string = map[Provider]string{
	Provider(none.ProviderName):      string(none.ProviderName),
	Provider(maxminddb.ProviderName): string(maxminddb.ProviderName),
	Provider(maxmind.ProviderName):   string(maxmind.ProviderName),
}

var providerUnmarshalMap map[string]Provider = map[string]Provider{
	string(none.ProviderName):      Provider(none.ProviderName),
	string(maxminddb.ProviderName): Provider(maxminddb.ProviderName),
	string(maxmind.ProviderName):   Provider(maxmind.ProviderName),
}

func (p Provider) MarshalText() ([]byte, error) {
	return config.MarshalEnum(p, providerMarshalMap)
}

func (p *Provider) UnmarshalText(text []byte) error {
	provider, err := config.UnmarshalEnum(providerUnmarshalMap, text)
	if err != nil {
		return nil
	}
	*p = provider
	return nil
}
