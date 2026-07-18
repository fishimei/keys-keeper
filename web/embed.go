package web

import "embed"

// Dist holds built frontend assets under dist/.
// Build with: cd web && npm run build
//
//go:embed all:dist
var Dist embed.FS
