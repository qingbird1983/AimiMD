//go:build windows

package translate

import (
	"net/url"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// systemProxyURL reads the Windows system proxy, the one browsers and
// PowerShell use. Go's default transport only reads environment variables, so
// the free Google endpoint would otherwise dial direct and time out behind a
// local proxy.
func systemProxyURL() *url.URL {
	key, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer key.Close()

	enabled, _, err := key.GetIntegerValue("ProxyEnable")
	if err != nil || enabled == 0 {
		return nil
	}
	server, _, err := key.GetStringValue("ProxyServer")
	if err != nil {
		return nil
	}
	return proxyFromServer(server)
}

// proxyFromServer accepts "host:port" or "http=host:port;https=host:port".
func proxyFromServer(server string) *url.URL {
	server = strings.TrimSpace(server)
	if server == "" {
		return nil
	}
	if !strings.Contains(server, "=") {
		return parseProxyURL(server)
	}
	var httpAddr string
	for _, part := range strings.Split(server, ";") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		scheme := strings.ToLower(strings.TrimSpace(kv[0]))
		addr := strings.TrimSpace(kv[1])
		if addr == "" {
			continue
		}
		if scheme == "https" {
			return parseProxyURL(addr)
		}
		if scheme == "http" {
			httpAddr = addr
		}
	}
	return parseProxyURL(httpAddr)
}

func parseProxyURL(addr string) *url.URL {
	if addr == "" {
		return nil
	}
	if !strings.Contains(addr, "://") {
		addr = "http://" + addr
	}
	u, err := url.Parse(addr)
	if err != nil || u.Host == "" {
		return nil
	}
	return u
}
