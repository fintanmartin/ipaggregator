package ipaggregator

import (
	"encoding/json"
	"net/netip"

	badger "github.com/dgraph-io/badger/v4"
	"github.com/fintanmartin/ipaggregator/types"
)

type Overrides struct {
	Flagged     *bool   `json:"flagged,omitempty"`
	Mobile      *bool   `json:"mobile,omitempty"`
	Country     *string `json:"country,omitempty"`
	CountryCode *string `json:"country_code,omitempty"`
	Region      *string `json:"region,omitempty"`
	RegionCode  *string `json:"region_code,omitempty"`
	City        *string `json:"city,omitempty"`
	Timezone    *string `json:"timezone,omitempty"`
}

type OverridesStore struct {
	db *badger.DB
}

func NewOverridesStore(db *badger.DB) *OverridesStore {
	return &OverridesStore{db: db}
}

func (s *OverridesStore) Close() error {
	return s.db.Close()
}

func (s *OverridesStore) ApplyOverrides(ipData *types.IPData) error {
	return s.db.View(func(txn *badger.Txn) error {
		var overrides Overrides

		// ASN overrides
		if ipData.AS.ASN != "" {
			item, err := txn.Get(s.getASNKey(ipData.AS.ASN))
			if err == nil {
				err = item.Value(func(val []byte) error {
					return json.Unmarshal(val, &overrides)
				})
			}
			if err != nil && err != badger.ErrKeyNotFound {
				return err
			}
		}

		// Exact IP overrides
		if ipData.IP.IsValid() {
			item, err := txn.Get(s.getIPKey(ipData.IP))
			if err == nil {
				err = item.Value(func(val []byte) error {
					return json.Unmarshal(val, &overrides)
				})
			}
			if err != nil && err != badger.ErrKeyNotFound {
				return err
			}
		}

		// Apply overrides
		if overrides.Flagged != nil {
			ipData.Flagged = *overrides.Flagged
		}
		if overrides.Mobile != nil {
			ipData.Mobile = *overrides.Mobile
		}
		if overrides.Country != nil {
			ipData.Geo.Country = *overrides.Country
		}
		if overrides.CountryCode != nil {
			ipData.Geo.CountryCode = *overrides.CountryCode
		}
		if overrides.Region != nil {
			ipData.Geo.Region = *overrides.Region
		}
		if overrides.RegionCode != nil {
			ipData.Geo.RegionCode = *overrides.RegionCode
		}
		if overrides.City != nil {
			ipData.Geo.City = *overrides.City
		}
		if overrides.Timezone != nil {
			ipData.Geo.Timezone = *overrides.Timezone
		}

		return nil
	})
}

func (s *OverridesStore) GetIPOverrides(ip netip.Addr) (Overrides, error) {
	var overrides Overrides
	err := s.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(s.getIPKey(ip))
		if err != nil {
			return err
		}
		return item.Value(func(val []byte) error {
			return json.Unmarshal(val, &overrides)
		})
	})
	if err != nil {
		return Overrides{}, err
	}

	return overrides, nil
}

func (s *OverridesStore) GetASNOverrides(asn string) (Overrides, error) {
	var overrides Overrides
	err := s.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(s.getASNKey(asn))
		if err != nil {
			return err
		}
		return item.Value(func(val []byte) error {
			return json.Unmarshal(val, &overrides)
		})
	})
	if err != nil {
		return Overrides{}, err
	}

	return overrides, nil
}

func (s *OverridesStore) SetIPOverrides(ip netip.Addr, overrides Overrides) error {
	bytes, err := json.Marshal(overrides)
	if err != nil {
		return err
	}

	return s.db.Update(func(txn *badger.Txn) error {
		return txn.Set(s.getIPKey(ip), bytes)
	})
}

func (s *OverridesStore) SetASNOverrides(asn string, overrides Overrides) error {
	bytes, err := json.Marshal(overrides)
	if err != nil {
		return err
	}

	return s.db.Update(func(txn *badger.Txn) error {
		return txn.Set(s.getASNKey(asn), bytes)
	})
}

func (s *OverridesStore) DeleteIPOverrides(ip netip.Addr) error {
	return s.db.Update(func(txn *badger.Txn) error {
		return txn.Delete(s.getIPKey(ip))
	})
}

func (s *OverridesStore) DeleteASNOverrides(asn string) error {
	return s.db.Update(func(txn *badger.Txn) error {
		return txn.Delete(s.getASNKey(asn))
	})
}

func (s *OverridesStore) getIPKey(ip netip.Addr) []byte {
	return []byte("ip:" + ip.String())
}

func (s *OverridesStore) getASNKey(asn string) []byte {
	return []byte("asn:" + asn)
}
