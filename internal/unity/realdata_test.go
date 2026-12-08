package unity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDecodeRealData decodes every texture and sprite under the folders in
// UNITY_TEST_DIRS (separated by the OS list separator). It is skipped when
// the variable is unset; the pixel comparison with UnityPy is done by
// tools/unitydump.
func TestDecodeRealData(t *testing.T) {
	dirs := os.Getenv("UNITY_TEST_DIRS")
	if dirs == "" {
		t.Skip("UNITY_TEST_DIRS is not set")
	}
	for _, dir := range strings.Split(dirs, string(filepath.ListSeparator)) {
		env, err := LoadFolder(dir, func(p string, err error) { t.Errorf("load %s: %v", p, err) })
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, o := range env.Objects() {
			if o.ClassID != ClassTexture2D && o.ClassID != ClassSprite {
				continue
			}
			if _, _, err := DecodeForTest(o); err != nil {
				t.Errorf("%s %d: %v", o.File.Name, o.PathID, err)
			}
			n++
		}
		t.Logf("%s: %d images", dir, n)
	}
}
