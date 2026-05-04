package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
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
		log.Fatalf("error reading config file: %v\n", err)
	}

	var cfg ipaggregator.Config
	if err = yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("error parsing config file: %v\n", err)
	}

	aggregator, err := ipaggregator.New(&cfg)
	if err != nil {
		log.Fatalf("error initializing IPAggregator: %v\n", err)
	}
	defer aggregator.Close()

	http.HandleFunc("/{ip}", func(w http.ResponseWriter, r *http.Request) {
		ip, err := parseIP(r.PathValue("ip"))
		if err != nil {
			log.Printf("invalid IP address: %v\n", err)
			http.Error(w, "Invalid IP address", http.StatusBadRequest)
			return
		}

		ipData := aggregator.GatherIPData(ip)

		resp, err := json.Marshal(ipData)
		if err != nil {
			http.Error(w, "Error processing IP data", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Access-Control-Allow-Origin", cfg.Server.CORSAllowedOrigin)
		w.Header().Set("Content-Type", "application/json")
		w.Write(resp)
	})

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("starting server on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func parseIP(ipStr string) (netip.Addr, error) {
	if len(ipStr) > 39 || ipStr == "" {
		return netip.Addr{}, fmt.Errorf("invalid IP address")
	}

	ip, err := netip.ParseAddr(ipStr)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("invalid IP address: %w", err)
	}

	return ip, nil
}
