package plugins

import (
	"fmt"
	"strings"
)

const (
	httpMaxBody      = 1 << 20
	httpTimeout      = 15
	httpMaxRedirects = 5
)

// HTTPGet fetches an http/https URL and returns its status code and up to
// 1 MiB of the response body. Other URL schemes are rejected.
//
// It deliberately avoids net/http (and its large TLS/HTTP/2 dependencies) to
// keep the packaged binaries small: on Windows it calls WinHTTP directly, on
// other platforms it uses the system curl. Redirects are followed up to five
// times.
func HTTPGet(rawurl string) (HTTPResult, error) {
	raw := strings.TrimSpace(rawurl)
	u, err := parseHTTPURL(raw)
	if err != nil {
		return HTTPResult{}, err
	}
	for hop := 0; hop <= httpMaxRedirects; hop++ {
		res, loc, err := httpGetOncePlatform(u, raw)
		if err != nil {
			return HTTPResult{}, err
		}
		if loc != "" && isRedirect(res.Status) {
			if hop == httpMaxRedirects {
				return HTTPResult{}, fmt.Errorf("too many redirects")
			}
			nextRaw, err := resolveHTTPURL(u, loc)
			if err != nil {
				return HTTPResult{}, err
			}
			if u, err = parseHTTPURL(nextRaw); err != nil {
				return HTTPResult{}, err
			}
			raw = nextRaw
			continue
		}
		return res, nil
	}
	return HTTPResult{}, fmt.Errorf("too many redirects")
}

func isRedirect(status int) bool {
	switch status {
	case 301, 302, 303, 307, 308:
		return true
	}
	return false
}

type parsedHTTPURL struct {
	scheme     string // http or https
	host       string // hostname without brackets or port
	hostPort   string // host[:port] as used for the Host header
	port       string
	requestURI string // path and query, always starting with "/"
}

// parseHTTPURL parses the small subset of URLs plugins need (http/https,
// host, optional port, path/query) without importing net/url.
func parseHTTPURL(raw string) (parsedHTTPURL, error) {
	var p parsedHTTPURL
	raw = strings.TrimSpace(raw)
	scheme, rest, ok := strings.Cut(raw, "://")
	if !ok {
		return p, fmt.Errorf("only http and https URLs are supported")
	}
	p.scheme = strings.ToLower(scheme)
	if p.scheme != "http" && p.scheme != "https" {
		return p, fmt.Errorf("only http and https URLs are supported")
	}
	if i := strings.IndexByte(rest, '#'); i >= 0 {
		rest = rest[:i]
	}
	var tail string
	if i := strings.IndexAny(rest, "/?"); i >= 0 {
		rest, tail = rest[:i], rest[i:]
	}
	if at := strings.LastIndexByte(rest, '@'); at >= 0 {
		rest = rest[at+1:]
	}
	p.hostPort = rest
	if p.hostPort == "" || strings.ContainsAny(p.hostPort, " \t\r\n") {
		return p, fmt.Errorf("invalid URL %q", raw)
	}
	host := p.hostPort
	if strings.HasPrefix(host, "[") {
		if end := strings.IndexByte(host, ']'); end >= 0 {
			p.host = host[1:end]
			if end+1 < len(host) && host[end+1] == ':' {
				p.port = host[end+2:]
			}
		}
	} else if i := strings.LastIndexByte(host, ':'); i >= 0 {
		p.host = host[:i]
		p.port = host[i+1:]
	} else {
		p.host = host
	}
	if p.host == "" {
		return p, fmt.Errorf("invalid URL %q", raw)
	}
	if p.port != "" {
		for i := 0; i < len(p.port); i++ {
			if p.port[i] < '0' || p.port[i] > '9' {
				return p, fmt.Errorf("invalid URL port %q", p.port)
			}
		}
	}
	if p.scheme == "https" && p.port == "" {
		p.port = "443"
	} else if p.scheme == "http" && p.port == "" {
		p.port = "80"
	}
	p.requestURI = tail
	if p.requestURI == "" {
		p.requestURI = "/"
	} else if p.requestURI[0] != '/' {
		p.requestURI = "/" + p.requestURI
	}
	return p, nil
}

// resolveHTTPURL resolves a redirect Location against the current URL.
func resolveHTTPURL(base parsedHTTPURL, loc string) (string, error) {
	loc = strings.TrimSpace(loc)
	if loc == "" {
		return "", fmt.Errorf("empty redirect location")
	}
	lo := strings.ToLower(loc)
	if strings.HasPrefix(lo, "http://") || strings.HasPrefix(lo, "https://") {
		return loc, nil
	}
	if strings.HasPrefix(loc, "//") {
		return base.scheme + ":" + loc, nil
	}
	if strings.HasPrefix(loc, "/") {
		return base.scheme + "://" + base.hostPort + loc, nil
	}
	basePath := base.requestURI
	if i := strings.IndexAny(basePath, "?#"); i >= 0 {
		basePath = basePath[:i]
	}
	dir := basePath[:strings.LastIndexByte(basePath, '/')+1]
	return base.scheme + "://" + base.hostPort + dir + loc, nil
}
