package upgrade

import "github.com/nextlevelbuilder/goclaw/internal/upgrade/forkmigrations"

// RequiredSchemaVersion is the upstream schema migration version this binary requires.
// Bump this whenever adding a new SQL migration file to migrations/.
const RequiredSchemaVersion uint = forkmigrations.UpstreamVersion
