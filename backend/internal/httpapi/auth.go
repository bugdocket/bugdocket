package httpapi

import (
	"net/http"
	"strings"

	"bugdocket/internal/store"

	"github.com/gin-gonic/gin"
)

func (s *Server) user(c *gin.Context) (store.User, error) {
	if s.Store == nil {
		return store.User{}, store.ErrUnauthorized
	}
	if tok := bearerToken(c.Request); tok != "" {
		return s.Store.UserByAPIToken(c.Request.Context(), tok)
	}
	tok, err := c.Cookie("bugdocket_session")
	if err != nil || tok == "" {
		return store.User{}, store.ErrUnauthorized
	}
	return s.Store.UserBySession(c.Request.Context(), tok)
}

func (s *Server) owner(c *gin.Context) (store.User, error) {
	u, err := s.user(c)
	if err != nil {
		return u, err
	}
	if u.Role != "owner" {
		return u, store.ErrForbidden
	}
	return u, nil
}

func (s *Server) requireUser(c *gin.Context) (store.User, bool) {
	u, err := s.user(c)
	if err != nil {
		writeJSON(c, http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return u, false
	}
	return u, true
}

func (s *Server) requireOwner(c *gin.Context) (store.User, bool) {
	u, err := s.owner(c)
	if err != nil {
		writeErr(c, err)
		return u, false
	}
	return u, true
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	typ, tok, ok := strings.Cut(h, " ")
	if !ok || !strings.EqualFold(typ, "Bearer") {
		return ""
	}
	return strings.TrimSpace(tok)
}

func (s *Server) cookieSecure() bool {
	return strings.HasPrefix(strings.ToLower(s.PublicURL), "https://")
}

func (s *Server) securityHeaders() gin.HandlerFunc {
	hsts := s.cookieSecure()
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "frame-ancestors 'none'")
		if hsts {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}

func (s *Server) setSession(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("bugdocket_session", token, 30*24*3600, "/", "", s.cookieSecure(), true)
}

func (s *Server) clearSession(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("bugdocket_session", "", -1, "/", "", s.cookieSecure(), true)
}
