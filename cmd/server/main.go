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

	http.HandleFunc("GET /{ip}", func(w http.ResponseWriter, r *http.Request) {
		ip, err := parseIP(r.PathValue("ip"))
		if err != nil {
			log.Printf("invalid IP address: %v\n", err)
			http.Error(w, "Invalid IP address", http.StatusBadRequest)
			return
		}

		ipData := aggregator.GatherIPData(ip)

		writeJSON(w, ipData)
	})

	http.HandleFunc("GET /overrides/ip/{ip}", func(w http.ResponseWriter, r *http.Request) {
		ip, err := parseIP(r.PathValue("ip"))
		if err != nil {
			log.Printf("invalid IP address: %v\n", err)
			http.Error(w, "Invalid IP address", http.StatusBadRequest)
			return
		}

		overrides, err := aggregator.OverridesStore.GetIPOverrides(ip)
		if err != nil {
			log.Printf("failed to get IP overrides: %v\n", err)
			http.Error(w, "Failed to get IP overrides", http.StatusInternalServerError)
			return
		}

		writeJSON(w, overrides)
	})

	http.HandleFunc("PUT /overrides/ip/{ip}", func(w http.ResponseWriter, r *http.Request) {
		ip, err := parseIP(r.PathValue("ip"))
		if err != nil {
			log.Printf("invalid IP address: %v\n", err)
			http.Error(w, "Invalid IP address", http.StatusBadRequest)
			return
		}

		var overrides ipaggregator.Overrides
		if err := json.NewDecoder(r.Body).Decode(&overrides); err != nil {
			log.Printf("invalid request body: %v\n", err)
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if err := aggregator.OverridesStore.SetIPOverrides(ip, overrides); err != nil {
			log.Printf("failed to set IP overrides: %v\n", err)
			http.Error(w, "Failed to set IP overrides", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

	http.HandleFunc("GET /overrides/asn/{asn}", func(w http.ResponseWriter, r *http.Request) {
		asn := r.PathValue("asn")

		overrides, err := aggregator.OverridesStore.GetASNOverrides(asn)
		if err != nil {
			log.Printf("failed to get ASN overrides: %v\n", err)
			http.Error(w, "Failed to get ASN overrides", http.StatusInternalServerError)
			return
		}

		writeJSON(w, overrides)
	})

	http.HandleFunc("PUT /overrides/asn/{asn}", func(w http.ResponseWriter, r *http.Request) {
		asn := r.PathValue("asn")

		var overrides ipaggregator.Overrides
		if err := json.NewDecoder(r.Body).Decode(&overrides); err != nil {
			log.Printf("invalid request body: %v\n", err)
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if err := aggregator.OverridesStore.SetASNOverrides(asn, overrides); err != nil {
			log.Printf("failed to set ASN overrides: %v\n", err)
			http.Error(w, "Failed to set ASN overrides", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("starting server on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func writeJSON(w http.ResponseWriter, data any) {
	resp, err := json.Marshal(data)
	if err != nil {
		log.Printf("failed to marshal data: %v", err)
		http.Error(w, "Error marshaling data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(resp)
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
