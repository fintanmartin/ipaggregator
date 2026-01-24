package bgptools

const domain = "bgp.tools"

type Config struct {
	Enabled      bool     `yaml:"enabled"`
	UserAgent    string   `yaml:"user_agent"`
	TagBlacklist []string `yaml:"tag_blacklist"`
	TagWhitelist []string `yaml:"tag_whitelist"`
}
