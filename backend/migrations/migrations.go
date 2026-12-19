// Package migrations contains the versioned SQL files that build the database.
// They are embedded, so the compiled program can run them on any server.
package migrations

import "embed"

// Files holds every .sql file of this folder.
//
//go:embed *.sql
var Files embed.FS
