//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

// Package maxminddb provides access go GeoIP information stored
// in [MaxMind GeoIP® Databases].
//
// [MaxMind GeoIP® Databases]: https://www.maxmind.com/en/geoip-databases
package maxminddb

import (
	"context"
	"fmt"
	"log/slog"
	"net/netip"

	"github.com/oschwald/maxminddb-golang/v2"
	"github.com/tdrn-org/go-geoip"
	"golang.org/x/text/language"
)

// ProviderName of the MaxMindDB GeoIP provider.
const ProviderName geoip.ProviderName = "maxminddb"

// Provider provides access to GeoIP information via
// the MaxMind DB API.
type Provider struct {
	reader *maxminddb.Reader
	logger *slog.Logger
}

// New creates a [Provider] using the given config.
func New(config Config) (*Provider, error) {
	file, err := evalConfig(config)
	if err != nil {
		return nil, err
	}
	logger := slog.With(slog.Any("provider", ProviderName), slog.String("file", file))
	logger.Info("opening MaxMind GeoIP database...")
	reader, err := maxminddb.Open(file)
	if err != nil {
		return nil, fmt.Errorf("failed to open MaxMind GeoIP database %q (cause: %w)", file, err)
	}
	p := &Provider{
		reader: reader,
		logger: logger,
	}
	return p, nil
}

func evalConfig(config Config) (string, error) {
	file, err := config.GetFile()
	if err != nil {
		return "", err
	}
	return file, nil
}

// See [geoip.Provider.GetProviderName]
func (p *Provider) GetProviderName() geoip.ProviderName {
	return ProviderName
}

// See [geoip.Provider.LookupLocation]
func (p *Provider) LookupLocation(ctx context.Context, address netip.Addr) (*geoip.Location, error) {
	lookupLogger := p.logger.With(slog.String("address", address.String()))
	lookupLogger.Debug("looking up up address...")
	result := p.reader.Lookup(address)
	if !result.Found() {
		lookupLogger.Debug("not found")
		return geoip.NoLocation, nil
	}
	location := &geoip.Location{
		City:    make(geoip.LocalizedName),
		Country: make(geoip.LocalizedName),
	}
	err := p.decode(&result, &location.Lat, "location", "latitude")
	if err != nil {
		return nil, err
	}
	err = p.decode(&result, &location.Lon, "location", "longitude")
	if err != nil {
		return nil, err
	}
	err = p.decodeLocalizedName(&result, &location.City, "city", "names")
	if err != nil {
		return nil, err
	}
	err = p.decodeLocalizedName(&result, &location.Country, "country", "names")
	if err != nil {
		return nil, err
	}
	err = p.decode(&result, &location.CountryCode, "country", "iso_code")
	if err != nil {
		return nil, err
	}
	return location, nil
}

func (p *Provider) decode(result *maxminddb.Result, v any, path ...any) error {
	err := result.DecodePath(v, path...)
	if err != nil {
		return fmt.Errorf("failed to decode %v from MaxMind GeoIP database (cause: %w)", path, err)
	}
	return nil
}

func (p *Provider) decodeLocalizedName(result *maxminddb.Result, name *geoip.LocalizedName, path ...any) error {
	names := make(map[string]string)
	err := result.DecodePath(&names, path...)
	if err != nil {
		return fmt.Errorf("failed to decode %v from MaxMind GeoIP database (cause: %w)", path, err)
	}
	decoded := make(geoip.LocalizedName)
	for key, value := range names {
		locale, err := language.Parse(key)
		if err != nil {
			continue
		}
		decoded[locale] = value
	}
	*name = decoded
	return nil
}

func (p *Provider) Close() error {
	return p.reader.Close()
}
