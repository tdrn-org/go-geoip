//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package none

import (
	"context"
	"log/slog"
	"net/netip"

	"github.com/tdrn-org/go-geoip"
)

// ProviderName of the None (NoOp) provider.
const ProviderName geoip.ProviderName = "none"

// Provider implements the None (NoOp) provider.
type Provider struct {
	logger *slog.Logger
}

// Provider creates a None (NoOp) provider.
func New() *Provider {
	return &Provider{logger: slog.With("provider", ProviderName)}
}

// See [geoip.Provider.GetProviderName]
func (p *Provider) GetProviderName() geoip.ProviderName {
	return ProviderName
}

// See [geoip.Provider.LookupLocation]
func (p *Provider) LookupLocation(ctx context.Context, address netip.Addr) (*geoip.Location, error) {
	p.logger.Debug("looking up up address...", slog.String("address", address.String()))
	return geoip.NoLocation, nil
}

func (p *Provider) Close() error {
	return nil
}
