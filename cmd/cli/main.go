package main

import (
	"flag"
	"fmt"
	"net/netip"
	"os"

	"github.com/fintanmartin/ipaggregator"
	"go.yaml.in/yaml/v4"
)

func main() {
	cfgPath := flag.String("config", "./config.yml", "Path to config file")
	flag.Parse()

	data, err := os.ReadFile(*cfgPath)
	if err != nil {
		fmt.Printf("Error reading config file: %v\n", err)
		return
	}

	var cfg ipaggregator.Config
	if err = yaml.Unmarshal(data, &cfg); err != nil {
		fmt.Printf("Error parsing config file: %v\n", err)
		return
	}

	aggregator, err := ipaggregator.New(&cfg)
	if err != nil {
		fmt.Printf("Error initializing IPAggregator: %v\n", err)
		return
	}
	defer aggregator.Close()

	ip, err := netip.ParseAddr(os.Args[1])
	if err != nil {
		fmt.Printf("Invalid IP address: %s\n", os.Args[1])
		return
	}

	fmt.Printf("%v\n", aggregator.GatherIPData(ip))
}
