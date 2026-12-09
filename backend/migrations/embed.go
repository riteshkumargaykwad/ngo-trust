// Package migrations embeds the SQL migration files into the API binary, so a deployed
// container needs no extra files and always carries the schema it was built with.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
