package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func (s *Server) envelope(c *gin.Context) {
	dsnID, err := strconv.Atoi(c.Param("dsn_id"))
	if err != nil {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "bad dsn"})
		return
	}
	pub, sec := sentryAuth(c.Request)
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 2<<20))
	if err != nil {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "read"})
		return
	}
	if p, secret := dsnFromEnvelope(body); pub == "" && p != "" {
		pub, sec = p, secret
	}
	events := parseEnvelope(body)
	if len(events) == 0 {
		writeSentryID(c, envelopeHeaderEventID(body))
		return
	}
	var id string
	for _, ev := range events {
		eid, err := s.Store.Ingest(c.Request.Context(), dsnID, pub, sec, ev)
		if err != nil {
			writeErr(c, err)
			return
		}
		if id == "" {
			id = eid
		}
	}
	writeSentryID(c, id)
}

func (s *Server) storeJSON(c *gin.Context) {
	dsnID, err := strconv.Atoi(c.Param("dsn_id"))
	if err != nil {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "bad dsn"})
		return
	}
	pub, sec := sentryAuth(c.Request)
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 2<<20))
	if err != nil {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "read"})
		return
	}
	id, err := s.Store.Ingest(c.Request.Context(), dsnID, pub, sec, body)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeSentryID(c, id)
}

func writeSentryID(c *gin.Context, id string) {
	writeJSON(c, http.StatusOK, gin.H{"id": id})
}

func sentryAuth(r *http.Request) (pub, sec string) {
	pub = r.URL.Query().Get("sentry_key")
	sec = r.URL.Query().Get("sentry_secret")
	h := r.Header.Get("X-Sentry-Auth")
	for _, part := range strings.Split(h, ",") {
		part = strings.TrimSpace(strings.TrimPrefix(part, "Sentry"))
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		switch k {
		case "sentry_key":
			pub = strings.Trim(v, `"`)
		case "sentry_secret":
			sec = strings.Trim(v, `"`)
		}
	}
	return pub, sec
}

func envelopeHeaderEventID(body []byte) string {
	hdr, _, ok := cutLine(body)
	if !ok {
		return ""
	}
	var h struct {
		EventID string `json:"event_id"`
	}
	if json.Unmarshal(hdr, &h) != nil {
		return ""
	}
	id := strings.ReplaceAll(strings.ToLower(h.EventID), "-", "")
	if len(id) != 32 {
		return ""
	}
	return id
}

func dsnFromEnvelope(body []byte) (pub, sec string) {
	hdr, _, ok := cutLine(body)
	if !ok {
		return "", ""
	}
	var h struct {
		DSN string `json:"dsn"`
	}
	if json.Unmarshal(hdr, &h) != nil || h.DSN == "" {
		return "", ""
	}
	u, err := url.Parse(h.DSN)
	if err != nil || u.User == nil {
		return "", ""
	}
	pub = u.User.Username()
	sec, _ = u.User.Password()
	return pub, sec
}

func parseEnvelope(body []byte) [][]byte {
	_, rest, ok := cutLine(body)
	if !ok {
		return nil
	}
	var events [][]byte
	for len(rest) > 0 {
		itemHdr, rest2, ok := cutLine(rest)
		if !ok {
			break
		}
		rest = rest2
		itemHdr = bytes.TrimSpace(itemHdr)
		if len(itemHdr) == 0 {
			continue
		}
		var h struct {
			Type   string `json:"type"`
			Length int    `json:"length"`
		}
		if json.Unmarshal(itemHdr, &h) != nil {
			break
		}
		var payload []byte
		if h.Length > 0 {
			if len(rest) < h.Length {
				payload = rest
				rest = nil
			} else {
				payload = rest[:h.Length]
				rest = rest[h.Length:]
				if len(rest) > 0 && rest[0] == '\n' {
					rest = rest[1:]
				}
			}
		} else {
			payload, rest, _ = cutLine(rest)
		}
		if h.Type == "event" && len(bytes.TrimSpace(payload)) > 0 {
			events = append(events, payload)
		}
	}
	return events
}

func cutLine(b []byte) (line, rest []byte, ok bool) {
	i := bytes.IndexByte(b, '\n')
	if i < 0 {
		if len(b) == 0 {
			return nil, nil, false
		}
		return bytes.TrimRight(b, "\r"), nil, true
	}
	return bytes.TrimRight(b[:i], "\r"), b[i+1:], true
}
