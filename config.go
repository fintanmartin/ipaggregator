package ipaggregator

import "github.com/fintanmartin/ipaggregator/providers/bgptools"

type Config struct {
	Providers struct {
		BGPTools *bgptools.Config `yaml:"bgptools"`
	} `yaml:"providers"`
	Server struct {
		Host              string `yaml:"host"`
		Port              int    `yaml:"port"`
		CORSAllowedOrigin string `yaml:"cors_allowed_origin"`
	} `yaml:"server"`
}
