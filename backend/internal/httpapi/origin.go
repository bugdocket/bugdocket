package httpapi

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func trustedProxies() []string {
	return parseTrustedProxies(os.Getenv("TRUSTED_PROXIES"))
}

func parseTrustedProxies(raw string) []string {
	raw = strings.TrimSpace(raw)
	if strings.EqualFold(raw, "none") || strings.EqualFold(raw, "off") {
		return nil
	}
	if raw == "" {
		// ALB / NLB / other VPC load balancers. Loopback is not in these
		// ranges, so X-Forwarded-For is ignored on a laptop.
		return []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}
	}
	var out []string
	for _, p := range strings.Split(raw, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func originOf(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

func isLocalHTTP(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || !strings.EqualFold(u.Scheme, "http") {
		return false
	}
	host, _, err := net.SplitHostPort(u.Host)
	if err != nil {
		host = u.Host
	}
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

func (s *Server) allowedOrigins() map[string]struct{} {
	out := map[string]struct{}{}
	add := func(o string) {
		o = strings.TrimRight(strings.TrimSpace(o), "/")
		if o != "" {
			out[o] = struct{}{}
		}
	}
	add(originOf(s.PublicURL))
	fe := strings.TrimRight(strings.TrimSpace(s.Frontend), "/")
	pubHTTPS := strings.HasPrefix(strings.ToLower(strings.TrimSpace(s.PublicURL)), "https://")
	if fe != "" && !(pubHTTPS && !strings.HasPrefix(strings.ToLower(fe), "https://")) {
		add(fe)
	}
	if isLocalHTTP(s.PublicURL) {
		add("http://localhost:5173")
		add("http://127.0.0.1:5173")
		add("http://localhost:8080")
		add("http://127.0.0.1:8080")
	}
	return out
}

func requestOrigin(r *http.Request) string {
	if o := strings.TrimSpace(r.Header.Get("Origin")); o != "" {
		return strings.TrimRight(o, "/")
	}
	if ref := strings.TrimSpace(r.Header.Get("Referer")); ref != "" {
		return originOf(ref)
	}
	return ""
}

func ingestPath(path string) bool {
	return strings.HasSuffix(path, "/envelope/") || strings.HasSuffix(path, "/store/")
}

func loginOrInviteAccept(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	if r.URL.Path == "/api/login" {
		return true
	}
	return strings.HasPrefix(r.URL.Path, "/api/invites/") && r.URL.Path != "/api/invites/"
}

func logPath(path string) string {
	if strings.HasPrefix(path, "/api/invites/") {
		return "/api/invites/…"
	}
	return path
}

func (s *Server) csrfCookie() gin.HandlerFunc {
	allow := s.allowedOrigins()
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		if bearerToken(c.Request) != "" || ingestPath(c.Request.URL.Path) {
			c.Next()
			return
		}
		_, cookieErr := c.Cookie("bugdocket_session")
		needsOrigin := cookieErr == nil || loginOrInviteAccept(c.Request)
		if !needsOrigin {
			c.Next()
			return
		}
		origin := requestOrigin(c.Request)
		if _, ok := allow[origin]; !ok {
			writeJSON(c, http.StatusForbidden, gin.H{"error": "This request did not come from the bugdocket site. Open the app and try again."})
			c.Abort()
			return
		}
		c.Next()
	}
}
