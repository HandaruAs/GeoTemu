package migrations

import "embed"

// Files contains the ordered SQL migrations applied by cmd/migrate.
//
//go:embed *.up.sql
var Files embed.FS
