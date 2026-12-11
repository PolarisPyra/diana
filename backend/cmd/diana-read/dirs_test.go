package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDefaultDirs(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("XDG layout")
	}
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "cfg"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "data"))
	wd, _ := os.Getwd()
	defer os.Chdir(wd)
	os.Chdir(tmp)

	if d, user := defaultConfigDir(); !user || d != filepath.Join(tmp, "cfg", "diana") {
		t.Fatalf("no ./config: got %q user=%v", d, user)
	}
	if d, _ := userDataDir(); d != filepath.Join(tmp, "data", "diana") {
		t.Fatalf("data dir %q", d)
	}
	os.MkdirAll("config", 0o755)
	os.WriteFile(filepath.Join("config", "core.yaml"), nil, 0o644)
	if d, user := defaultConfigDir(); user || d != "config" {
		t.Fatalf("with ./config/core.yaml: got %q user=%v", d, user)
	}
}

func TestIsRemote(t *testing.T) {
	for dest, want := range map[string]bool{
		"myserver:/opt/diana": true, "user@host:titles": true,
		"/srv/www": false, "./a:b": false, "rel/dir": false, "": false,
	} {
		if got := isRemote(dest); got != want {
			t.Errorf("isRemote(%q) = %v", dest, got)
		}
	}
}
