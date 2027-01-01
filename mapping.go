//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package geoip

import (
	"context"
	"net/netip"
)

// NetworkMapping is used to define network to address mappings.
type NetworkMapping map[netip.Prefix]netip.Addr

// NewMappingProvider creates a new mapping provider backed up by
// the given provider and using the given mapping.
func NewMappingProvider(provider Provider, mapping NetworkMapping) Provider {
	if len(mapping) == 0 {
		return provider
	}
	return &mappingProvider{
		provider: provider,
		mapping:  mapping,
	}
}

type mappingProvider struct {
	provider Provider
	mapping  NetworkMapping
}

func (p *mappingProvider) GetProviderName() ProviderName {
	return p.provider.GetProviderName()
}

func (p *mappingProvider) LookupLocation(ctx context.Context, address netip.Addr) (*Location, error) {
	mappedAddress := address
	for mappingPrefix, mappingAddress := range p.mapping {
		if mappingPrefix.Contains(address) {
			mappedAddress = mappingAddress
			break
		}
	}
	return p.provider.LookupLocation(ctx, mappedAddress)
}

func (p *mappingProvider) Close() error {
	return p.provider.Close()
}
