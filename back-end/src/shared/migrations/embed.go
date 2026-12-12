// Package migrations embeds the SQL migration files.
package migrations

import "embed"

// FS holds the NNNN_name.{up,down}.sql files at its root.
//
//go:embed *
var FS embed.FS
