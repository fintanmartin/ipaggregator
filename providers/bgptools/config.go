package bgptools

import "time"

const domain = "bgp.tools"

type Config struct {
	Enabled          bool          `yaml:"enabled"`
	ResponseCacheTTL time.Duration `yaml:"response_cache_ttl"`
	UserAgent        string        `yaml:"user_agent"`
	TagBlacklist     []string      `yaml:"tag_blacklist"`
	TagWhitelist     []string      `yaml:"tag_whitelist"`
}
