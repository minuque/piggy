package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	legacyAppName = "pig"
	appName       = "piggy"
)

type dirMove struct {
	from string
	to   string
}

func legacyDirMoves(customAppName bool, customHome bool) []dirMove {
	var moves []dirMove
	add := func(base string, from string, to string) {
		if base != "" {
			moves = append(moves, dirMove{from: filepath.Join(base, from), to: filepath.Join(base, to)})
		}
	}
	if !customHome {
		home, _ := os.UserHomeDir()
		add(home, "."+legacyAppName, "."+appName)
	}
	if customAppName {
		return moves
	}
	config, _ := os.UserConfigDir()
	add(config, legacyAppName, appName)
	cache, _ := os.UserCacheDir()
	if cache != config {
		add(cache, legacyAppName, appName)
	}
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		if home != "" {
			add(filepath.Join(home, "Library", "Logs"), legacyAppName, appName)
		}
	}
	return moves
}

func migrateLegacyDirs(moves []dirMove) {
	for _, move := range moves {
		if _, err := os.Stat(move.to); !os.IsNotExist(err) {
			continue
		}
		if info, err := os.Stat(move.from); err != nil || !info.IsDir() {
			continue
		}
		if err := os.Rename(move.from, move.to); err != nil {
			log.Printf("migrate %s to %s: %v", move.from, move.to, err)
		}
	}
}

func migrateLegacyDataDirs() {
	customAppName := strings.TrimSpace(os.Getenv("PIG_APP_NAME")) != ""
	customHome := strings.TrimSpace(os.Getenv("PIG_HOME")) != ""
	migrateLegacyDirs(legacyDirMoves(customAppName, customHome))
}
