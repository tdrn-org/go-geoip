//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

// Package maxmind provides access go GeoIP information accessible
// via [MaxMind GeoIP® Web Services].
//
// [MaxMind GeoIP® Web Services]: https://www.maxmind.com/en/geoip-api-web-services
package maxmind

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"

	"github.com/tdrn-org/go-geoip"
	maxmindgeoip "github.com/tdrn-org/go-maxmind-geoip"
	"github.com/tdrn-org/go-maxmind-geoip/api"
	"golang.org/x/text/language"
)

// ProviderName of the MaxMindDB Web Service provider.
const ProviderName geoip.ProviderName = "maxmind"

// Provider provides access to GeoIP information via
// the MaxMind Web Service API.
type Provider struct {
	apiClient *maxmindgeoip.Client
	logger    *slog.Logger
}

// New creates a [Provider] using the given config.
func New(config Config) (*Provider, error) {
	url, username, password, httpClient, err := evalConfig(config)
	if err != nil {
		return nil, err
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	logger := slog.With(slog.Any("provider", ProviderName), slog.String("url", url.String()))
	apiClient, err := maxmindgeoip.NewClient(url, username, password, maxmindgeoip.WithHttpClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create MaxMind GeoIP Web Service client (cause: %w)", err)
	}
	p := &Provider{
		apiClient: apiClient,
		logger:    logger,
	}
	return p, nil
}

func evalConfig(config Config) (*url.URL, string, string, *http.Client, error) {
	url, err := config.GetURL()
	if err != nil {
		return nil, "", "", nil, err
	}
	username, err := config.GetUsername()
	if err != nil {
		return nil, "", "", nil, err
	}
	password, err := config.GetPassword()
	if err != nil {
		return nil, "", "", nil, err
	}
	httpClient, err := config.GetHttpClient()
	if err != nil {
		return nil, "", "", nil, err
	}
	return url, username, password, httpClient, nil
}

// See [geoip.Provider.GetProviderName]
func (p *Provider) GetProviderName() geoip.ProviderName {
	return ProviderName
}

// See [geoip.Provider.LookupLocation]
func (p *Provider) LookupLocation(ctx context.Context, address netip.Addr) (*geoip.Location, error) {
	lookupLogger := p.logger.With(slog.String("address", address.String()))
	lookupLogger.Debug("looking up up address...")
	response, err := p.apiClient.GetCity(ctx, address.String(), &api.GetCityParams{})
	if err != nil {
		apiErr, ok := errors.AsType[*maxmindgeoip.APIError](err)
		if ok {
			switch apiErr.Code {
			case maxmindgeoip.CodeIPAddressReserved, maxmindgeoip.CodeIPAddressNotFound:
				return geoip.NoLocation, nil
			case "":
				if apiErr.Status == http.StatusTooManyRequests {
					return nil, geoip.ErrRateLimitReached
				}
			}
		}
		return nil, fmt.Errorf("failed to lookup location via MaxMind GeoIP Web Service (cause: %w)", err)
	}
	if response.ApplicationvndMaxmindComCityJSON200 == nil {
		return nil, fmt.Errorf("errornous response from MaxMind GeoIP Web Service (status: %s)", response.Status())
	}
	return p.responseToLocation(response.ApplicationvndMaxmindComCityJSON200)
}

func (p *Provider) responseToLocation(response *api.CityResponse) (*geoip.Location, error) {
	if response.Location == nil {
		return nil, incompleteResponseErr("location")
	}
	if response.Location.Latitude == nil {
		return nil, incompleteResponseErr("location.latitude")
	}
	if response.Location.Longitude == nil {
		return nil, incompleteResponseErr("location.longitude")
	}
	// GeoLite does not provide City information.
	city := geoip.LocalizedName{}
	if response.City != nil {
		if response.City.Names == nil {
			return nil, incompleteResponseErr("city.names")
		}
		city = p.responseToLocalizedName(*response.City.Names)
	}
	country := geoip.LocalizedName{}
	if response.Country != nil {
		if response.Country.Names == nil {
			return nil, incompleteResponseErr("country.names")
		}
		country = p.responseToLocalizedName(*response.Country.Names)
	}
	countryCode := ""
	if response.Country.IsoCode != nil {
		countryCode = *response.Country.IsoCode
	}
	location := &geoip.Location{
		Lat:         float64(*response.Location.Latitude),
		Lon:         float64(*response.Location.Longitude),
		City:        city,
		Country:     country,
		CountryCode: countryCode,
	}
	return location, nil
}

func (p *Provider) responseToLocalizedName(response map[string]string) geoip.LocalizedName {
	name := make(geoip.LocalizedName)
	for key, value := range response {
		locale, err := language.Parse(key)
		if err != nil {
			continue
		}
		name[locale] = value
	}
	return name
}

func (p *Provider) Close() error {
	return nil
}

func incompleteResponseErr(missing string) error {
	return fmt.Errorf("incomplete response from MaxMind GeoIP Web Service; missing: %s", missing)
}
