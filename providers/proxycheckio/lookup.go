package proxycheckio

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
)

func (s *ProxycheckioProvider) LookupIP(ip netip.Addr) (*LookupResponse, error) {
	if cached, found := s.cache.Get(ip.String()); found {
		return cached.(*LookupResponse), nil
	}

	url := fmt.Sprintf("https://%s/v3/%s?short=1", domain, ip.String())
	if s.cfg.APIKey != "" {
		url += "&key=" + s.cfg.APIKey
	}

	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP status code %d", res.StatusCode)
	}

	var r LookupResponse
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return nil, err
	}

	s.cache.SetWithTTL(ip.String(), &r, s.cfg.ResponseCacheTTL)

	return &r, nil
}
