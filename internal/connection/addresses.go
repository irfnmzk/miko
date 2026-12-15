package connection

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	"github.com/irfnmzk/miko/internal/problem"
)

var errPrivateAddress = errors.New("this address is on a private network")

func checkServerURL(raw string, allowLocal bool) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" {
		return nil, problem.New("That is not a valid URL.")
	}
	if parsed.User != nil {
		return nil, problem.New("Put keys in the key field, not in the URL.")
	}
	parsed.Fragment = ""
	if parsed.Scheme == "https" {
		return parsed, nil
	}
	if parsed.Scheme == "http" && allowLocal && isLoopbackName(parsed.Hostname()) {
		return parsed, nil
	}
	return nil, problem.New("Only https:// servers can be connected.")
}

func isLoopbackName(host string) bool {
	if host == "localhost" {
		return true
	}
	address, err := netip.ParseAddr(host)
	return err == nil && address.IsLoopback()
}

func domainOf(serverURL string) string {
	parsed, err := url.Parse(serverURL)
	if err != nil {
		return serverURL
	}
	return parsed.Hostname()
}

func newHTTPClient(allowLocal bool, timeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, Control: addressGuard(allowLocal)}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		MaxIdleConnsPerHost:   4,
		IdleConnTimeout:       90 * time.Second,
	}
	return &http.Client{Transport: transport, Timeout: timeout}
}

func addressGuard(allowLocal bool) func(network string, address string, connection syscall.RawConn) error {
	return func(network string, address string, connection syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return fmt.Errorf("check address %s: %w", address, err)
		}
		ip, err := netip.ParseAddr(host)
		if err != nil {
			return fmt.Errorf("check address %s: %w", address, err)
		}
		if isPublic(ip.Unmap()) || (allowLocal && ip.Unmap().IsLoopback()) {
			return nil
		}
		return errPrivateAddress
	}
}

func isPublic(ip netip.Addr) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsInterfaceLocalMulticast() {
		return false
	}
	return !sharedAddressSpace.Contains(ip)
}

var sharedAddressSpace = netip.MustParsePrefix("100.64.0.0/10")
