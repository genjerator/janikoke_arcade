// Package arcade is the module root. It embeds the static assets, Markdown
// content and game data so the compiled server is a single self-contained
// binary with no runtime file dependencies.
package arcade

import "embed"

// StaticFS holds everything under static/ (compiled CSS, JS, images, favicon).
// Served such that a request for /static/x maps to the embedded static/x.
//
//go:embed static
var StaticFS embed.FS

// ContentFS holds the Markdown blog articles under content/.
//
//go:embed content
var ContentFS embed.FS

// DataFS holds the game catalog under data/.
//
//go:embed data
var DataFS embed.FS

// CabalFS holds the built Cabal (Commando Siege) demo under cabal/, a small
// static JS game the portal serves at /cabal. Built by commando-siege with
// base=/cabal/, so a request for /cabal/x maps to the embedded cabal/x.
// all: keeps dot/underscore-prefixed build files, if any.
//
//go:embed all:cabal
var CabalFS embed.FS
