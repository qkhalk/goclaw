package gateway

import (
	"regexp"
)

// senderIDPattern constrains pairing sender IDs: safe characters only (no
// control characters, prevents log injection), max 128 chars.
var senderIDPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:@-]*$`)

// IsValidSenderID checks that a pairing sender ID contains only safe characters.
// Canonical validator shared by the WS connect path (client-provided browser
// pairing sender) and the pairing RPC methods; internal/mcp keeps its own
// mirrored copy because importing gateway from mcp would drag in the server.
func IsValidSenderID(id string) bool {
	return len(id) <= 128 && senderIDPattern.MatchString(id)
}
