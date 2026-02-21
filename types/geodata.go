package types

type GeoData struct {
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
	Region      string `json:"region,omitempty"`
	RegionCode  string `json:"region_code,omitempty"`
	City        string `json:"city,omitempty"`
	Timezone    string `json:"timezone,omitempty"`
}

func (g GeoData) IsZero() bool {
	return g.Country == "" && g.CountryCode == "" && g.Region == "" && g.RegionCode == "" && g.City == "" && g.Timezone == ""
}
