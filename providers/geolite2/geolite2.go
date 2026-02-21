package geolite2

import (
	"fmt"
	"strings"

	"github.com/fintanmartin/ipaggregator/types"
	"github.com/oschwald/maxminddb-golang/v2"
)

type GeoLite2Provider struct {
	cfg *Config
	db  *maxminddb.Reader
}

func New(cfg *Config) (*GeoLite2Provider, error) {
	db, err := maxminddb.Open(cfg.DBPath)
	if err != nil {
		return nil, err
	}

	if db.Metadata.DatabaseType != "GeoLite2-City" {
		return nil, fmt.Errorf("unknown database type %v, expected GeoLite2-City", db.Metadata.DatabaseType)
	}

	return &GeoLite2Provider{
		cfg: cfg,
		db:  db,
	}, nil
}

func (s *GeoLite2Provider) Close() error {
	return s.db.Close()
}

func (s *GeoLite2Provider) PopulateIPData(ipData *types.IPData) error {
	var record struct {
		Country struct {
			ISOCode string            `maxminddb:"iso_code"`
			Names   map[string]string `maxminddb:"names"`
		} `maxminddb:"country"`
		City struct {
			Names map[string]string `maxminddb:"names"`
		} `maxminddb:"city"`
		Location struct {
			Timezone string `maxminddb:"time_zone"`
		} `maxminddb:"location"`
		RegisteredCountry struct {
			ISOCode string            `maxminddb:"iso_code"`
			Names   map[string]string `maxminddb:"names"`
		} `maxminddb:"registered_country"`
		Subdivisions []struct {
			ISOCode string            `maxminddb:"iso_code"`
			Names   map[string]string `maxminddb:"names"`
		} `maxminddb:"subdivisions"`
	}

	if err := s.db.Lookup(ipData.IP).Decode(&record); err != nil {
		return err
	}

	if record.Country.ISOCode != "" {
		ipData.Geo.Country = record.Country.Names["en"]
		ipData.Geo.CountryCode = strings.ToLower(record.Country.ISOCode)
	} else if record.RegisteredCountry.ISOCode != "" {
		ipData.Geo.Country = record.RegisteredCountry.Names["en"]
		ipData.Geo.CountryCode = strings.ToLower(record.RegisteredCountry.ISOCode)
	}

	if city, ok := record.City.Names["en"]; ok && city != "" {
		ipData.Geo.City = city
	}

	if record.Location.Timezone != "" {
		ipData.Geo.Timezone = record.Location.Timezone
	}

	if len(record.Subdivisions) > 0 {
		ipData.Geo.Region = record.Subdivisions[0].Names["en"]
		ipData.Geo.RegionCode = strings.ToLower(record.Subdivisions[0].ISOCode)
	}

	return nil
}

func (s *GeoLite2Provider) Name() string {
	return "geolite2"
}
