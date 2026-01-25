# About
Program I made to aggregate IP intelligence from various sources as a free alternative to enterprise tier IP lookup services.

I needed about 20-30k unique IP lookups per day for another project of mine so the rate-limited free tiers of services like Proxycheck.io weren't enough for me.

Said project makes no money so it wouldn't make sense to spend hundreds of dollars a month on higher usage limits, leading to me creating this tool instead.

# Current Providers
| Provider                                                                  | Ratelimited             | Works Offline | VPN/Proxy Detection | Mobile Detection | Geolocation
| :------------------------------------------------------------------------ | :---------------------: | :-----------: | :-----------------: | :--------------: | :---------:
| [bgp.tools](https://bgp.tools)                                            | No                      | No            | Yes                 | Yes              | No
| [GeoLite2](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data/) | No                      | Yes           | No                  | No               | Yes
| [Proxycheck.io](https://proxycheck.io/)                                   | Yes, 1k queries per day | No            | Yes                 | Yes              | Yes

# Usage
Read [config.yml](https://github.com/fintanmartin/ipaggregator/blob/main/config.yml) and edit it as required.

The program can be run as either a CLI app or a webserver that returns a JSON document containing the IP data.

## Webserver
`go run ./cmd/server`

Starts listening for HTTP connections on the host and port specified in config.yml. IPs can be queried via `http://{host}/{ip}`.
### Example Response
```
{
  "ip": "146.70.121.2",
  "flagged": true,
  "mobile": false,
  "range": "146.70.121.2/25",
  "as": {
    "asn": "AS9009",
    "name": "M247 Ltd"
  },
  "geo": {
    "country": "United Kingdom",
    "country_code": "gb",
    "region": "England",
    "region_code": "eng",
    "timezone": "Europe/London"
  }
}
```

## CLI
`go run ./cmd/cli {ip}`

Prints the IP data in a human readable format.
