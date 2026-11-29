//go:build !js

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"glonk.dev/engine"

	"github.com/kyrokohan/skyspear/internal/game"
)

// folders fills in where the worlds and the settings are kept: in the config folder,
// unless the flags named a folder for the worlds.
func folders(opts *game.Options) error {
	dir, dirErr := os.UserConfigDir()
	if dirErr == nil {
		opts.Settings = filepath.Join(dir, "skyspear", "settings.json")
	}
	if opts.SavePath == "" && opts.Worlds == "" {
		if dirErr != nil {
			return fmt.Errorf("no folder to save worlds in (%w): name one with -worlds", dirErr)
		}
		opts.Worlds = filepath.Join(dir, "skyspear", "worlds")

		// The first version of the game, then called gocraft, kept its one world in a
		// file in its own folder. It is not read and not touched; the title says that
		// it is there.
		if old := filepath.Join(dir, "gocraft", "world.sav"); isFile(old) {
			opts.OldSave = old
		}
	}
	return nil
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// play runs the game in the terminal until it quits.
func play(g *game.Game, mouse bool) error {
	return engine.Run(context.Background(), g, engine.Config{FPS: 30, Mouse: mouse})
}
