package unity

import (
	"bytes"
	"encoding/hex"
	"os"
	"testing"
)

// Vectors made by tools/unitytpk/make_vectors.py with Python's lzma module
// (FORMAT_RAW, LZMA1) and UnityPy's compress_lzma, which writes the props
// byte and dict size in front of the raw stream.
func TestLZMAVectors(t *testing.T) {
	b, err := os.ReadFile("testdata/lzma_vectors.txt")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, line := range bytes.Split(bytes.TrimSpace(b), []byte("\n")) {
		f := bytes.Fields(line)
		comp, _ := hex.DecodeString(string(f[0]))
		want, _ := hex.DecodeString(string(f[1]))
		got, err := lzmaDecode(comp[0], comp[5:], int64(len(want)))
		if err != nil {
			t.Fatalf("vector %d: %v", n, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("vector %d: output differs", n)
		}
		n++
	}
	if n < 10 {
		t.Fatalf("only %d vectors", n)
	}
}

func TestLZ4Roundtrip(t *testing.T) {
	// "aaaaaaaa..." as one literal run plus one overlapping match: token
	// 0x1F (1 literal, match length 15+), literal 'a', offset 1, extra 5.
	src := []byte{0x1f, 'a', 1, 0, 5, 0x10, 'b'}
	got, err := lz4Block(src, 1+4+15+5+1)
	if err != nil {
		t.Fatal(err)
	}
	want := append(bytes.Repeat([]byte("a"), 25), 'b')
	if !bytes.Equal(got, want) {
		t.Fatalf("got %q", got)
	}
	if _, err := lz4Block(src[:3], 26); err == nil {
		t.Fatal("truncated block accepted")
	}
}
