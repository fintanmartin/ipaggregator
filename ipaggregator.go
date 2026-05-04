package ipaggregator

import (
	"fmt"
	"log"
	"net/netip"

	badger "github.com/dgraph-io/badger/v4"
	"github.com/fintanmartin/ipaggregator/providers/bgptools"
	"github.com/fintanmartin/ipaggregator/providers/geolite2"
	"github.com/fintanmartin/ipaggregator/providers/proxycheckio"
	"github.com/fintanmartin/ipaggregator/types"
)

type IPAggregator struct {
	cfg            *Config
	providers      []Provider
	OverridesStore *OverridesStore
}

func New(cfg *Config) (*IPAggregator, error) {
	aggregator := &IPAggregator{
		cfg: cfg,
	}

	db, err := badger.Open(badger.DefaultOptions(cfg.Overrides.DBPath))
	if err != nil {
		return nil, fmt.Errorf("failed to open overrides database: %w", err)
	}
	aggregator.OverridesStore = NewOverridesStore(db)

	if cfg.Providers.Proxycheckio.Enabled {
		proxycheckioProvider, err := proxycheckio.New(cfg.Providers.Proxycheckio)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize provider proxycheck.io: %w", err)
		}
		aggregator.providers = append(aggregator.providers, proxycheckioProvider)
	}

	if cfg.Providers.BGPTools.Enabled {
		bgptoolsProvider, err := bgptools.New(cfg.Providers.BGPTools)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize provider bgp.tools: %w", err)
		}
		aggregator.providers = append(aggregator.providers, bgptoolsProvider)
	}

	if cfg.Providers.Geolite2.Enabled {
		geolite2Provider, err := geolite2.New(cfg.Providers.Geolite2)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize provider geolite2: %w", err)
		}
		aggregator.providers = append(aggregator.providers, geolite2Provider)
	}

	return aggregator, nil
}

func (s *IPAggregator) Close() error {
	if s.OverridesStore != nil {
		if err := s.OverridesStore.Close(); err != nil {
			return fmt.Errorf("failed to close overrides store: %w", err)
		}
	}

	for _, provider := range s.providers {
		if err := provider.Close(); err != nil {
			return fmt.Errorf("failed to close provider %s: %w", provider.Name(), err)
		}
	}

	return nil
}

func (s *IPAggregator) GatherIPData(ip netip.Addr) *types.IPData {
	ipData := types.NewIPData(ip)

	for _, provider := range s.providers {
		if err := provider.PopulateIPData(ipData); err != nil {
			log.Printf("failed to gather IP data from provider %s: %v", provider.Name(), err)
		}
	}

	// Apply overrides
	err := s.OverridesStore.ApplyOverrides(ipData)
	if err != nil {
		log.Printf("failed to apply overrides: %v", err)
	}

	return ipData
}
