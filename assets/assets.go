// Package assets embeds the static web assets (templates, CSS, JS, images) served by the goreportcard web app.
// The embed directive must live alongside the assets it embeds, so it lives here rather than in the main package.
package assets

import "embed"

// FS holds the embedded assets directory.
//
//go:embed *
var FS embed.FS
