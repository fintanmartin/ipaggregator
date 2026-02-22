package proxycheckio

import (
	"net/netip"
	"strings"

	"github.com/fintanmartin/ipaggregator/internal/cache"
	"github.com/fintanmartin/ipaggregator/types"
)

type ProxycheckioProvider struct {
	cfg   *Config
	cache *cache.Cache
}

func New(cfg *Config) (*ProxycheckioProvider, error) {
	return &ProxycheckioProvider{
		cfg:   cfg,
		cache: cache.New(),
	}, nil
}

func (s *ProxycheckioProvider) Close() error {
	return nil
}

func (s *ProxycheckioProvider) PopulateIPData(ipData *types.IPData) error {
	r, err := s.LookupIP(ipData.IP)
	if err != nil {
		return err
	}

	if r.Network.ASN != "" {
		ipData.AS.ASN = r.Network.ASN
	}
	if r.Network.Organisation != "" {
		ipData.AS.Name = r.Network.Organisation
	}

	if r.Network.Range != "" {
		prefix, err := netip.ParsePrefix(r.Network.Range)
		if err != nil {
			return err
		}

		ipData.Range = prefix
	}

	if r.Network.Type == "Wireless" {
		ipData.Mobile = true
	}

	if r.Network.Type == "Hosting" ||
		r.Detections.Proxy ||
		r.Detections.VPN ||
		r.Detections.Compromised ||
		r.Detections.Tor ||
		r.Detections.Anonymous ||
		r.Detections.Risk >= s.cfg.RiskThreshold {

		ipData.Flagged = true
	}

	if r.Location.CountryName != "" {
		ipData.Geo.Country = r.Location.CountryName
	}
	if r.Location.CountryCode != "" {
		ipData.Geo.CountryCode = strings.ToLower(r.Location.CountryCode)
	}
	if r.Location.RegionName != "" {
		ipData.Geo.Region = r.Location.RegionName
	}
	if r.Location.RegionCode != "" {
		ipData.Geo.RegionCode = strings.ToLower(r.Location.RegionCode)
	}
	if r.Location.CityName != "" {
		ipData.Geo.City = r.Location.CityName
	}
	if r.Location.Timezone != "" {
		ipData.Geo.Timezone = r.Location.Timezone
	}

	return nil
}

func (s *ProxycheckioProvider) Name() string {
	return "proxycheck.io"
}
