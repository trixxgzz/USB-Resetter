package ui

import "embed"

// FS holds the desktop UI assets.
//
//go:embed index.html styles.css app.js favicon.png
var FS embed.FS
