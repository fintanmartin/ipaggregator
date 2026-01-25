package ipaggregator

import (
	"fmt"
	"log"
	"net/netip"

	"github.com/fintanmartin/ipaggregator/providers/bgptools"
	"github.com/fintanmartin/ipaggregator/types"
)

type Provider interface {
	PopulateIPData(ipData *types.IPData) error
	Name() string
}

type IPAggregator struct {
	cfg       *Config
	providers []Provider
}

func New(cfg *Config) (*IPAggregator, error) {
	aggregator := &IPAggregator{
		cfg: cfg,
	}

	if cfg.Providers.BGPTools.Enabled {
		bgptoolsProvider, err := bgptools.New(cfg.Providers.BGPTools)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize provider bgp.tools: %w", err)
		}
		aggregator.providers = append(aggregator.providers, bgptoolsProvider)
	}

	return aggregator, nil
}

func (s *IPAggregator) GatherIPData(ip netip.Addr) *types.IPData {
	ipData := &types.IPData{
		IP: ip,
	}

	for _, provider := range s.providers {
		if err := provider.PopulateIPData(ipData); err != nil {
			log.Printf("failed to gather IP data from provider %s: %v", provider.Name(), err)
		}
	}

	return ipData
}
