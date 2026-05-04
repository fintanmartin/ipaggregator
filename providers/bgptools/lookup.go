package bgptools

import (
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"
)

type LookupResponse struct {
	ASN         int
	IP          netip.Addr
	BGPPrefix   netip.Prefix
	CountryCode string
	Registry    string
	Allocated   time.Time
	ASName      string
}

func (s *BGPToolsProvider) LookupIP(ip netip.Addr) (*LookupResponse, error) {
	if cached, found := s.cache.Get(ip.String()); found {
		return cached.(*LookupResponse), nil
	}

	conn, err := net.Dial("tcp", fmt.Sprintf("%s:43", domain))
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if _, err = conn.Write([]byte(fmt.Sprintf("begin\r\n%s\r\nend\r\n", ip.String()))); err != nil {
		return nil, err
	}

	res := make([]byte, 4096)
	if _, err = conn.Read(res); err != nil {
		return nil, err
	}

	// Example response:
	// AS      | IP     | BGP Prefix| CC | Registry | Allocated  | AS Name
	// 13335   | 1.1.1.1| 1.1.1.0/24| US | ARIN     | 2010-07-14 | Cloudflare, Inc.

	parts := strings.Split(string(res), "|")
	if len(parts) < 7 {
		return nil, fmt.Errorf("unexpected response format")
	}

	respStruct := &LookupResponse{
		CountryCode: strings.TrimSpace(parts[3]),
		Registry:    strings.TrimSpace(parts[4]),
		ASName:      strings.TrimSpace(strings.Split(parts[6], "\r\n")[0]),
	}

	respStruct.ASN, err = strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return nil, err
	}

	respStruct.IP, err = netip.ParseAddr(strings.TrimSpace(parts[1]))
	if err != nil {
		return nil, err
	}

	respStruct.BGPPrefix, err = netip.ParsePrefix(strings.TrimSpace(parts[2]))
	if err != nil {
		return nil, err
	}

	respStruct.Allocated, err = time.Parse("2006-01-02", strings.TrimSpace(parts[5]))
	if err != nil {
		return nil, err
	}

	s.cache.SetWithTTL(ip.String(), respStruct, s.cfg.ResponseCacheTTL)

	return respStruct, nil
}
