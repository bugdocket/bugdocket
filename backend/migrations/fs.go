// Package migrations embeds the SQL files goose applies at process start.
package migrations

import "embed"

// FS is the goose SQL files in this directory.
//
//go:embed *.sql
var FS embed.FS
