package httpx

import (
	"bytes"
	"compress/zlib"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// zlibOf compresses n zero bytes: a few KiB that inflate to n bytes.
func zlibOf(t *testing.T, n int) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	if _, err := zw.Write(make([]byte, n)); err != nil {
		t.Fatal(err)
	}
	zw.Close()
	return buf.Bytes()
}

func TestReadLimited(t *testing.T) {
	small := zlibOf(t, 1<<20)
	zr, _ := zlib.NewReader(bytes.NewReader(small))
	out, err := ReadLimited(zr)
	if err != nil || len(out) != 1<<20 {
		t.Fatalf("1 MiB: len %d err %v", len(out), err)
	}

	bomb := zlibOf(t, int(MaxInflated)+1)
	if len(bomb) > 100<<10 {
		t.Fatalf("bomb is %d bytes, expected a small payload", len(bomb))
	}
	zr, _ = zlib.NewReader(bytes.NewReader(bomb))
	if out, err := ReadLimited(zr); !errors.Is(err, ErrTooLarge) || out != nil {
		t.Fatalf("bomb: len %d err %v, want ErrTooLarge", len(out), err)
	}

	exact := zlibOf(t, int(MaxInflated))
	zr, _ = zlib.NewReader(bytes.NewReader(exact))
	if out, err := ReadLimited(zr); err != nil || int64(len(out)) != MaxInflated {
		t.Fatalf("exactly MaxInflated: len %d err %v", len(out), err)
	}
}

func TestLimitBody(t *testing.T) {
	old := MaxBody
	MaxBody = 1024
	t.Cleanup(func() { MaxBody = old })

	// Declared length over the limit: 413 before the handler runs.
	r := httptest.NewRequest("POST", "/", strings.NewReader(strings.Repeat("x", 2048)))
	w := httptest.NewRecorder()
	if LimitBody(w, r) {
		t.Fatal("oversized Content-Length accepted")
	}
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status %d, want 413", w.Code)
	}

	// Unknown length (chunked) that grows past the limit: Body fails and
	// returns nothing.
	r = httptest.NewRequest("POST", "/", io.MultiReader(strings.NewReader(strings.Repeat("x", 2048))))
	r.ContentLength = -1
	w = httptest.NewRecorder()
	if !LimitBody(w, r) {
		t.Fatal("chunked request refused up front")
	}
	b, err := Body(r)
	var mbe *http.MaxBytesError
	if !errors.As(err, &mbe) || b != nil {
		t.Fatalf("chunked oversize: len %d err %v, want MaxBytesError and no data", len(b), err)
	}

	// Within the limit: unchanged.
	r = httptest.NewRequest("POST", "/", strings.NewReader("hello"))
	w = httptest.NewRecorder()
	if !LimitBody(w, r) {
		t.Fatal("small body refused")
	}
	if b, err := Body(r); err != nil || string(b) != "hello" {
		t.Fatalf("small body: %q %v", b, err)
	}
}
