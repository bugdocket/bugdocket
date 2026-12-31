package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"bugdocket/internal/slack"

	"github.com/gin-gonic/gin"
)

func (s *Server) envelope(c *gin.Context, listener string) {
	dsnID, err := strconv.Atoi(c.Param("dsn_id"))
	if err != nil {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "bad dsn"})
		return
	}
	body, err := readIngestBody(c.Request)
	if err != nil {
		code, msg := ingestReadStatus(err)
		writeJSON(c, code, gin.H{"error": msg})
		return
	}
	pub, sec := sentryAuth(c.Request)
	if p, secret := dsnFromEnvelope(body); pub == "" && p != "" {
		pub, sec = p, secret
	}
	if !s.authenticateIngest(c, dsnID, pub, sec, listener) {
		return
	}
	events, err := parseEnvelope(body)
	if err != nil {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(events) == 0 {
		writeSentryID(c, envelopeHeaderEventID(body))
		return
	}
	var id string
	for _, ev := range events {
		res, err := s.Store.Ingest(c.Request.Context(), dsnID, pub, sec, ev, listener)
		if err != nil {
			writeErr(c, err)
			return
		}
		s.notifySlack(res.Notify)
		if res.Regressed {
			s.pushLinearIssue(c.Request.Context(), res.OrganisationID, res.PublicID)
		}
		if id == "" {
			id = res.EventID
		}
	}
	writeSentryID(c, id)
}

func (s *Server) storeJSON(c *gin.Context, listener string) {
	dsnID, err := strconv.Atoi(c.Param("dsn_id"))
	if err != nil {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "bad dsn"})
		return
	}
	body, err := readIngestBody(c.Request)
	if err != nil {
		code, msg := ingestReadStatus(err)
		writeJSON(c, code, gin.H{"error": msg})
		return
	}
	pub, sec := sentryAuth(c.Request)
	if !s.authenticateIngest(c, dsnID, pub, sec, listener) {
		return
	}
	res, err := s.Store.Ingest(c.Request.Context(), dsnID, pub, sec, body, listener)
	if err != nil {
		writeErr(c, err)
		return
	}
	s.notifySlack(res.Notify)
	if res.Regressed {
		s.pushLinearIssue(c.Request.Context(), res.OrganisationID, res.PublicID)
	}
	writeSentryID(c, res.EventID)
}

func (s *Server) authenticateIngest(c *gin.Context, dsnID int, pub, sec, listener string) bool {
	if s.Store == nil {
		writeJSON(c, http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return false
	}
	if err := s.Store.AuthenticateIngest(c.Request.Context(), dsnID, pub, sec, listener); err != nil {
		writeErr(c, err)
		return false
	}
	if retry, ok := s.allowIngest(pub, c.ClientIP()); !ok {
		c.Header("Retry-After", strconv.Itoa(retry))
		writeJSON(c, http.StatusTooManyRequests, gin.H{"error": "Too many events. Try again shortly."})
		return false
	}
	return true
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

func parseEnvelope(body []byte) ([][]byte, error) {
	_, rest, ok := cutLine(body)
	if !ok {
		return nil, nil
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
				return nil, errIncompleteEnvelope
			}
			payload = rest[:h.Length]
			rest = rest[h.Length:]
			if len(rest) > 0 && rest[0] == '\n' {
				rest = rest[1:]
			}
		} else {
			payload, rest, _ = cutLine(rest)
		}
		if h.Type == "event" && len(bytes.TrimSpace(payload)) > 0 {
			events = append(events, payload)
		}
	}
	return events, nil
}

func (s *Server) notifySlack(job *slack.NotifyJob) {
	if job == nil {
		return
	}
	j := *job
	j.Link = slack.IssueURL(s.Frontend, s.PublicURL, j.PublicID)
	// Enqueue returns immediately. The lane posts at one per second so a
	// burst of new issues does not hit Slack's per-channel posting limit.
	s.slackQueue().Enqueue(j)
}

func (s *Server) deliverSlack(ctx context.Context, j slack.NotifyJob) error {
	cli := s.slackBot()
	posted, err := cli.PostIssue(ctx, j)
	if err != nil {
		s.log().Warn("slack notify dropped", "err", err, "issue", j.PublicID, "channel", j.Channel, "kind", string(j.Kind))
		return err
	}
	if s.Store != nil && (j.Kind == slack.KindNew || j.Kind == slack.KindRegression) && j.IssueID != "" {
		if posted.TS == "" {
			s.log().Warn("slack notify missing message ts", "issue", j.PublicID, "channel", j.Channel)
		} else if err := s.saveSlackParent(ctx, j, posted); err != nil {
			s.log().Warn("slack notify parent not saved", "err", err, "issue", j.PublicID)
		}
	}
	if name, add := slack.ReactionChange(j.Kind); name != "" && j.ThreadTS != "" {
		ch := posted.Channel
		if ch == "" {
			ch = j.Channel
		}
		var err error
		if add {
			err = cli.AddReaction(ctx, j.Token, ch, j.ThreadTS, name)
		} else {
			err = cli.RemoveReaction(ctx, j.Token, ch, j.ThreadTS, name)
		}
		if err != nil {
			s.log().Warn("slack reaction failed", "err", err, "issue", j.PublicID, "name", name)
		}
	}
	return nil
}

// saveSlackParent stores the message ts used for later thread replies.
// The timeout is so a stuck database does not hold the channel's send lane.
func (s *Server) saveSlackParent(ctx context.Context, j slack.NotifyJob, posted slack.PostResult) error {
	saveCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return s.Store.SaveIssueSlackMessage(saveCtx, j.IssueID, posted.Channel, posted.TS)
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
