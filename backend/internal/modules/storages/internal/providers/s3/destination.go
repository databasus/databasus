package s3

import (
	"net"
	"net/url"
	"strings"

	"databasus-backend/internal/modules/storages/internal/providers"
)

func (s Settings) GetDestination() (providers.FileDestination, bool) {
	return providers.FileDestination{
		Endpoint:             s.getAddress(),
		Region:               s.Region,
		Bucket:               s.Bucket,
		Prefix:               s.Prefix,
		IsVirtualHostedStyle: s.IsVirtualHostedStyle,
	}, s.ObjectLockDays != nil
}

func (s Settings) MatchesDestination(original providers.FileDestination) bool {
	if original.Endpoint == "" || original.Bucket == "" {
		return false
	}
	current, _ := s.GetDestination()
	original.Endpoint = Settings{Endpoint: original.Endpoint, Region: original.Region}.getAddress()
	return current.Endpoint != "" && current == original
}

func getAWSHost(region string) string {
	return "s3." + region + ".amazonaws.com"
}

func (s Settings) parseEndpoint() (*url.URL, error) {
	endpoint := s.Endpoint
	if endpoint == "" {
		endpoint = getAWSHost(s.Region)
	}

	if !strings.Contains(endpoint, ":/") {
		endpoint = "https://" + endpoint
	}

	return url.Parse(endpoint)
}

func (s Settings) getAddress() string {
	address, err := s.parseEndpoint()
	if err != nil || address.Hostname() == "" {
		return ""
	}

	address.User = nil
	address.RawQuery = ""
	address.Fragment = ""
	address.ForceQuery = false
	port := address.Port()
	if port == "" {
		port = "443"
		if address.Scheme == "http" {
			port = "80"
		}
	}
	address.Host = net.JoinHostPort(strings.ToLower(address.Hostname()), port)
	return address.String()
}
