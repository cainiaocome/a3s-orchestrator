package ui

import "embed"

// Assets contains the web cockpit files from ui/public, embedded into the
// orchestrator binary.
//
//go:embed public
var Assets embed.FS
