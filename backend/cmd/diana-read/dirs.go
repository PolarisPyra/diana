package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Default folders when --config / --workdir are not given:
//
//	config:  ./config if it has a core.yaml (running from a server install or
//	         the repo), otherwise the user config folder: $XDG_CONFIG_HOME/diana
//	         (~/.config/diana), %AppData%\diana on Windows,
//	         ~/Library/Application Support/diana on macOS.
//	workdir: where titles/ (extracted images) and logs/ go. The current folder
//	         when the config is ./config, otherwise the user data folder:
//	         $XDG_DATA_HOME/diana (~/.local/share/diana), %LocalAppData%\diana
//	         on Windows, ~/Library/Application Support/diana on macOS.

// defaultConfigDir returns the config folder and whether it is the
// per-user one.
func defaultConfigDir() (string, bool) {
	if _, err := os.Stat(filepath.Join("config", "core.yaml")); err == nil {
		return "config", false
	}
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "diana"), true
	}
	return "config", false
}

// userDataDir is the per-user data folder for diana.
func userDataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		if d := os.Getenv("LocalAppData"); d != "" {
			return filepath.Join(d, "diana"), nil
		}
		return "", errors.New("%LocalAppData% is not set")
	case "darwin", "ios":
		d, err := os.UserConfigDir() // ~/Library/Application Support
		if err != nil {
			return "", err
		}
		return filepath.Join(d, "diana"), nil
	}
	if d := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(d) {
		return filepath.Join(d, "diana"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "diana"), nil
}

// absAll makes the non-empty relative paths absolute, so they still point
// at the same place after a chdir to the workdir.
func absAll(paths ...*string) error {
	for _, p := range paths {
		if *p == "" || filepath.IsAbs(*p) {
			continue
		}
		a, err := filepath.Abs(*p)
		if err != nil {
			return err
		}
		*p = a
	}
	return nil
}

// isRemote reports whether an rsync destination is host:path.
func isRemote(dest string) bool {
	if runtime.GOOS == "windows" && filepath.VolumeName(dest) != "" {
		return false
	}
	before, _, found := strings.Cut(dest, ":")
	return found && !strings.ContainsAny(before, "/\\")
}
