package unity

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestFolderFiles checks the walk against what UnityPy's fsspec walk lists
// for the same tree: a symlinked root is followed, symlinks below it are
// listed as files.
func TestFolderFiles(t *testing.T) {
	tmp := t.TempDir()
	real := filepath.Join(tmp, "real")
	for _, d := range []string{filepath.Join(real, "sub"), filepath.Join(tmp, "other")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{filepath.Join(real, "a"), filepath.Join(real, "sub", "b"), filepath.Join(tmp, "other", "c")} {
		if err := os.WriteFile(f, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{
		filepath.Join(real, "linkdir"): filepath.Join(tmp, "other"),
		filepath.Join(tmp, "rootlink"): real,
		filepath.Join(real, "loop"):    real,
	} {
		if err := os.Symlink(target, link); err != nil {
			t.Skip("symlinks not available:", err)
		}
	}
	for _, root := range []string{real, filepath.Join(tmp, "rootlink")} {
		got, err := folderFiles(root)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{
			filepath.Join(root, "a"),
			filepath.Join(root, "linkdir"),
			filepath.Join(root, "loop"),
			filepath.Join(root, "sub", "b"),
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v\nwant %v", root, got, want)
		}
	}
	if _, err := folderFiles(filepath.Join(tmp, "missing")); err == nil {
		t.Error("missing folder: no error")
	}
}
