package types

type ASData struct {
	ASN  string `json:"asn"`
	Name string `json:"name"`
}

func (a ASData) IsZero() bool {
	return a.ASN == "" && a.Name == ""
}
