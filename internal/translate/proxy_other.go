//go:build !windows

package translate

import "net/url"

// systemProxyURL is only read on Windows; elsewhere Go's default transport
// already honours HTTP_PROXY and HTTPS_PROXY.
func systemProxyURL() *url.URL { return nil }
