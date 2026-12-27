package httpapi

import (
	"fmt"
	"net/http"
	"strings"

	"bugdocket/internal/store"

	"github.com/gin-gonic/gin"
)

func (s *Server) slackChannels(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	org, err := s.Store.GetOrg(c.Request.Context(), u.OrganisationID)
	if err != nil {
		writeErr(c, err)
		return
	}
	token := ""
	if org.SlackBotToken != nil {
		token = strings.TrimSpace(*org.SlackBotToken)
	}
	if token == "" {
		writeErr(c, fmt.Errorf("%w: add Slack under Notifications first", store.ErrBadRequest))
		return
	}
	s.writeSlackChannels(c, token)
}

func (s *Server) previewSlackChannels(c *gin.Context) {
	if _, ok := s.requireOwner(c); !ok {
		return
	}
	var body struct {
		SlackBotToken string `json:"slack_bot_token"`
	}
	if !bindJSON(c, &body) {
		return
	}
	token := strings.TrimSpace(body.SlackBotToken)
	if token == "" {
		writeErr(c, fmt.Errorf("%w: Slack bot token required", store.ErrBadRequest))
		return
	}
	s.writeSlackChannels(c, token)
}

func (s *Server) writeSlackChannels(c *gin.Context, token string) {
	if err := s.slackBot().CheckBotToken(c.Request.Context(), token); err != nil {
		writeErr(c, fmt.Errorf("%w: %s", store.ErrBadRequest, err.Error()))
		return
	}
	channels, err := s.slackBot().ListChannels(c.Request.Context(), token)
	if err != nil {
		writeErr(c, fmt.Errorf("%w: %s", store.ErrBadRequest, err.Error()))
		return
	}
	writeJSON(c, http.StatusOK, channels)
}
