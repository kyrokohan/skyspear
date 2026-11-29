package main

import (
	"glonk.dev/web"

	"github.com/kyrokohan/skyspear/internal/game"
)

// folders leaves the game with none: a web page has no folders, so its worlds and
// settings are not kept, and the title says so.
func folders(*game.Options) error { return nil }

// play runs the game in a web page, drawn by glonk.js: see glonk.dev/web. The page always
// has the pointer. Quitting gives the page back. It does not return.
func play(g *game.Game, _ bool) error {
	web.Run(g, 30)
	return nil
}
