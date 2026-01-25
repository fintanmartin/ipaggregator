package proxycheckio

const domain = "proxycheck.io"

type Config struct {
	Enabled       bool   `yaml:"enabled"`
	APIKey        string `yaml:"api_key"`
	RiskThreshold int    `yaml:"risk_threshold"`
}
