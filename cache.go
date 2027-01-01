//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package geoip

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"

	"github.com/tdrn-org/go-cache"
)

// LocationCache is used to cache [Location] information.
type LocationCache cache.KeyValue[string, *Location]

// NewCachingProvider creates a new caching provider backed up by
// the given provider and using the given cache.
func NewCachingProvider(provider Provider, cache LocationCache) Provider {
	if cache == nil {
		return provider
	}
	return &cachingProvider{
		provider: provider,
		cache:    cache,
		logger:   slog.With("provider", fmt.Sprintf("cached:%s", provider.GetProviderName())),
	}
}

type cachingProvider struct {
	provider Provider
	cache    LocationCache
	logger   *slog.Logger
}

func (p *cachingProvider) GetProviderName() ProviderName {
	return p.provider.GetProviderName()
}

func (p *cachingProvider) LookupLocation(ctx context.Context, address netip.Addr) (*Location, error) {
	cacheKey := address.StringExpanded()
	cachedLocation, err := p.cache.Get(ctx, cacheKey)
	if errors.Is(err, cache.ErrNotFound) {
		cachedLocation, err = p.provider.LookupLocation(ctx, address)
		if err != nil {
			return nil, err
		}
		p.cache.Put(ctx, cacheKey, cachedLocation)
	} else if err != nil {
		return nil, err
	} else {
		p.logger.Debug("using cached location info", slog.String("address", address.String()))
	}
	return cachedLocation, nil
}

func (p *cachingProvider) Close() error {
	return p.provider.Close()
}
