package types

import (
	"fmt"
	"net/netip"
)

type IPData struct {
	IP      netip.Addr   `json:"ip"`
	Flagged bool         `json:"flagged"`
	Mobile  bool         `json:"mobile"`
	Range   netip.Prefix `json:"range,omitzero"`
	AS      ASData       `json:"as,omitzero"`
	Geo     GeoData      `json:"geo,omitzero"`
}

func NewIPData(ip netip.Addr) *IPData {
	return &IPData{
		IP:  ip,
		AS:  ASData{},
		Geo: GeoData{},
	}
}

func (i *IPData) String() string {
	s := fmt.Sprintf(`IP: %s
Range: %s
Flagged: %t
Mobile: %t`,
		i.IP,
		i.Range,
		i.Flagged,
		i.Mobile,
	)

	if !i.AS.IsZero() {
		s += fmt.Sprintf("\nASN: %s - %s", i.AS.ASN, i.AS.Name)
	}

	if i.Geo.Country != "" {
		s += fmt.Sprintf("\nCountry: %s (%s)", i.Geo.Country, i.Geo.CountryCode)
	}

	if i.Geo.Region != "" {
		s += fmt.Sprintf("\nRegion: %s (%s)", i.Geo.Region, i.Geo.RegionCode)
	}

	if i.Geo.City != "" {
		s += fmt.Sprintf("\nCity: %s", i.Geo.City)
	}

	if i.Geo.Timezone != "" {
		s += fmt.Sprintf("\nTimezone: %s", i.Geo.Timezone)
	}

	return s
}
