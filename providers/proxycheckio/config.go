package proxycheckio

import "time"

const domain = "proxycheck.io"

type Config struct {
	Enabled          bool          `yaml:"enabled"`
	APIKey           string        `yaml:"api_key"`
	RiskThreshold    int           `yaml:"risk_threshold"`
	ResponseCacheTTL time.Duration `yaml:"response_cache_ttl"`
}
