package bgptools

import (
	"bufio"
	"fmt"
	"net/http"
	"net/url"
)

func (s *BGPToolsProvider) FetchASNsByTag(tag string) ([]string, error) {
	cached, found := s.cache.Get(tag)
	if found {
		return cached.([]string), nil
	}

	req := http.Request{
		Method: "GET",
		URL: &url.URL{
			Scheme: "https",
			Host:   domain,
			Path:   fmt.Sprintf("/tags/%s.txt", tag),
		},
		Header: http.Header{
			"User-Agent": []string{s.cfg.UserAgent},
		},
	}

	res, err := http.DefaultClient.Do(&req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch ASN list for tag %s: HTTP status %d", tag, res.StatusCode)
	}

	if res.Header.Get("Content-Type") != "text/plain; charset=utf-8" {
		return nil, fmt.Errorf("recieved unexpected content type while fetching ASN list for tag %s: %s", tag, res.Header.Get("Content-Type"))
	}

	var asns []string

	scanner := bufio.NewScanner(res.Body)
	for scanner.Scan() {
		asns = append(asns, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	s.cache.Set(tag, asns)

	return asns, nil
}

func (s *BGPToolsProvider) GetWhitelistedASNMap() (map[string]bool, error) {
	return s.compileASNMap(s.cfg.TagWhitelist)
}

func (s *BGPToolsProvider) GetBlacklistedASNMap() (map[string]bool, error) {
	return s.compileASNMapWithExclusions(s.cfg.TagBlacklist, s.cfg.TagWhitelist)
}

func (s *BGPToolsProvider) GetMobileASNMap() (map[string]bool, error) {
	return s.compileASNMapWithExclusions([]string{"mobile"}, []string{
		"dsl",
		"satnet",
		"biznet",
	})
}

func (s *BGPToolsProvider) compileASNList(tags []string) ([]string, error) {
	var list []string

	for _, tag := range tags {
		asns, err := s.FetchASNsByTag(tag)
		if err != nil {
			return nil, err
		}
		list = append(list, asns...)
	}

	return list, nil
}

func (s *BGPToolsProvider) compileASNMap(tags []string) (map[string]bool, error) {
	asnList, err := s.compileASNList(tags)
	if err != nil {
		return nil, err
	}

	m := make(map[string]bool)
	for _, asn := range asnList {
		m[asn] = true
	}

	return m, nil
}

func (s *BGPToolsProvider) compileASNMapWithExclusions(tags []string, excludedTags []string) (map[string]bool, error) {
	exclude, err := s.compileASNMap(excludedTags)
	if err != nil {
		return nil, err
	}

	asnList, err := s.compileASNList(tags)
	if err != nil {
		return nil, err
	}

	m := make(map[string]bool)
	for _, asn := range asnList {
		if !exclude[asn] {
			m[asn] = true
		}
	}

	return m, nil
}
