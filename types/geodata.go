package types

import (
	"time"
)

type GeoData struct {
	Country     string        `json:"country"`
	CountryCode string        `json:"country_code"`
	Region      string        `json:"region,omitempty"`
	RegionCode  string        `json:"region_code,omitempty"`
	Timezone    time.Location `json:"timezone"`
}
