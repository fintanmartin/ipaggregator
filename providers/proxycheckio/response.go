package proxycheckio

type LookupResponse struct {
	Status    string `json:"status"`
	Message   string `json:"message"`
	QueryTime int    `json:"query_time"`
	Address   string `json:"address"`
	Network   struct {
		ASN          string `json:"asn"`
		Range        string `json:"range"`
		Hostname     string `json:"hostname"`
		Provider     string `json:"provider"`
		Organisation string `json:"organisation"`
		Type         string `json:"type"`
	} `json:"network"`
	Location struct {
		ContinentName string  `json:"continent_name"`
		ContinentCode string  `json:"continent_code"`
		CountryName   string  `json:"country_name"`
		CountryCode   string  `json:"country_code"`
		RegionName    string  `json:"region_name"`
		RegionCode    string  `json:"region_code"`
		CityName      string  `json:"city_name"`
		PostalCode    string  `json:"postal_code"`
		Latitude      float64 `json:"latitude"`
		Longitude     float64 `json:"longitude"`
		Timezone      string  `json:"timezone"`
		Currency      struct {
			Code   string `json:"code"`
			Name   string `json:"name"`
			Symbol string `json:"symbol"`
		} `json:"currency"`
	} `json:"location"`
	DeviceEstimate struct {
		Address int `json:"address"`
		Subnet  int `json:"subnet"`
	} `json:"device_estimate"`
	Detections struct {
		Proxy       bool   `json:"proxy"`
		VPN         bool   `json:"vpn"`
		Compromised bool   `json:"compromised"`
		Scraper     bool   `json:"scraper"`
		Tor         bool   `json:"tor"`
		Hosting     bool   `json:"hosting"`
		Anonymous   bool   `json:"anonymous"`
		Risk        int    `json:"risk"`
		Confidence  int    `json:"confidence"`
		FirstSeen   string `json:"first_seen"`
		LastSeen    string `json:"last_seen"`
	} `json:"detections"`
	Operator struct {
		Name       string   `json:"name"`
		Url        string   `json:"url"`
		Anonymity  string   `json:"anonymity"`
		Popularity string   `json:"popularity"`
		Protocols  []string `json:"protocols"`
		Policies   struct {
			AdFiltering        bool `json:"ad_filtering"`
			FreeAccess         bool `json:"free_access"`
			PaidAccess         bool `json:"paid_access"`
			PortForwarding     bool `json:"port_forwarding"`
			Logging            bool `json:"logging"`
			AnonymousPayments  bool `json:"anonymous_payments"`
			CryptoPayments     bool `json:"crypto_payments"`
			TraceableOwnership bool `json:"traceable_ownership"`
		} `json:"policies"`
	} `json:"operator"`
	LastUpdated string `json:"last_updated"`
}
