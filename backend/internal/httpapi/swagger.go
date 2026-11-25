package httpapi

import (
	"net/http"

	"github.com/swaggest/swgui"
	"github.com/swaggest/swgui/v5emb"
)

func swaggerUI() http.Handler {
	return v5emb.NewHandlerWithConfig(swgui.Config{
		Title:       "bugdocket API",
		SwaggerJSON: "/openapi.yaml",
		BasePath:    "/swagger/",
		SettingsUI: map[string]string{
			"withCredentials":      "true",
			"persistAuthorization": "true",
		},
	})
}
