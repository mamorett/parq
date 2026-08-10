package web

import "embed"

// Dist holds the compiled frontend assets, baked into the binary at build
// time. The frontend (web/dist) is produced by `npm run build` and embedded
// via the //go:embed directive, so the resulting binary has no external file
// dependencies at runtime.
//
//go:embed all:dist
var Dist embed.FS
