//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

// Package geoip provides access to GeoIP information via
// various providers.
package geoip

import (
	"context"
	"errors"
	"io"
	"math"
	"net/netip"
)

var (
	// ErrRateLimitReached indicates a provider will only respond
	// to further queries after a cool-down period.
	ErrRateLimitReached error = errors.New("rate limit reached")
)

// ProviderName represents the GeoIP provider.
type ProviderName string

func (p ProviderName) String() string {
	return string(p)
}

// Provider interface defines the basic provider interface for GeoIP providers.
type Provider interface {
	// GetProviderName gets the provider name.
	GetProviderName() ProviderName
	// LookupLocation
	LookupLocation(ctx context.Context, address netip.Addr) (*Location, error)
	io.Closer
}

// Location defines the GeoIP location details.
type Location struct {
	// Lat contains the latitude.
	Lat float64
	// Lon contains the longitude.
	Lon float64
	// City contains the city name (may be empty).
	City LocalizedName
	// Country contains the country name (may be empty).
	Country LocalizedName
	// CountryCode contains the country code (may be empty).
	CountryCode string
}

// NoLocation indicates no location info is available.
var NoLocation *Location = &Location{
	Lat:     math.NaN(),
	Lon:     math.NaN(),
	City:    LocalizedName{},
	Country: LocalizedName{},
}

// Equal compares whether two locations are equal.
// Equality is based on Lat/Lon only.
func (i *Location) Equal(i2 *Location) bool {
	if i.IsNoLocation() && i2.IsNoLocation() {
		return true
	}
	return i.Lat == i2.Lat && i.Lon == i2.Lon
}

// IsNoLocation determines wether this location matches
// [NoLocation].
func (i *Location) IsNoLocation() bool {
	return math.IsNaN(i.Lat) || math.IsNaN(i.Lon)
}
