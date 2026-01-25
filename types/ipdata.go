package types

import (
	"fmt"
	"net/netip"
)

type IPData struct {
	IP      netip.Addr   `json:"ip"`
	Range   netip.Prefix `json:"range"`
	Flagged bool         `json:"flagged"`
	Mobile  bool         `json:"mobile"`
	AS      *ASData      `json:"as"`
	Geo     *GeoData     `json:"geo,omitzero"`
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

	if i.AS != nil {
		s += fmt.Sprintf("\nASN: %s - %s", i.AS.ASN, i.AS.Name)
	}

	if i.Geo != nil {
		s += fmt.Sprintf(`
Country: %s
Region: %s
Timezone: %s`,
			i.Geo.Country,
			i.Geo.Region,
			i.Geo.Timezone.String(),
		)
	}

	return s
}
