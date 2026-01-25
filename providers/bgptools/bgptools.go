package bgptools

import (
	"fmt"

	"github.com/fintanmartin/ipaggregator/internal/cache"
	"github.com/fintanmartin/ipaggregator/types"
)

type BGPToolsProvider struct {
	cfg             *Config
	cache           *cache.Cache
	blacklistedASNs map[string]bool
	mobileASNs      map[string]bool
}

func New(cfg *Config) (*BGPToolsProvider, error) {
	bgptools := &BGPToolsProvider{
		cfg:   cfg,
		cache: cache.New(),
	}

	var err error
	bgptools.blacklistedASNs, err = bgptools.GetBlacklistedASNMap()
	if err != nil {
		return nil, err
	}
	bgptools.mobileASNs, err = bgptools.GetMobileASNMap()
	if err != nil {
		return nil, err
	}

	return bgptools, nil
}

func (s *BGPToolsProvider) Close() error {
	return nil
}

func (s *BGPToolsProvider) PopulateIPData(ipData *types.IPData) error {
	lookupRes, err := s.LookupIP(ipData.IP)
	if err != nil {
		return err
	}

	ipData.Range = lookupRes.BGPPrefix
	ipData.AS.ASN = fmt.Sprintf("AS%d", lookupRes.ASN)
	ipData.AS.Name = lookupRes.ASName
	if !ipData.Mobile {
		ipData.Mobile = s.mobileASNs[ipData.AS.ASN]
	}
	if !ipData.Flagged {
		ipData.Flagged = s.blacklistedASNs[ipData.AS.ASN]
	}

	return nil
}

func (s *BGPToolsProvider) Name() string {
	return "bgp.tools"
}
