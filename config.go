package ipaggregator

import (
	"github.com/fintanmartin/ipaggregator/providers/bgptools"
	"github.com/fintanmartin/ipaggregator/providers/geolite2"
	"github.com/fintanmartin/ipaggregator/providers/proxycheckio"
)

type Config struct {
	Providers struct {
		BGPTools     *bgptools.Config     `yaml:"bgptools"`
		Geolite2     *geolite2.Config     `yaml:"geolite2"`
		Proxycheckio *proxycheckio.Config `yaml:"proxycheckio"`
	} `yaml:"providers"`
	Overrides struct {
		DBPath string `yaml:"db_path"`
	} `yaml:"overrides"`
	Server struct {
		Host              string `yaml:"host"`
		Port              int    `yaml:"port"`
		CORSAllowedOrigin string `yaml:"cors_allowed_origin"`
	} `yaml:"server"`
}
