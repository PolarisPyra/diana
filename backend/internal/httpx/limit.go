package httpx

import (
	"errors"
	"io"
	"net/http"
)

// Size limits for untrusted input. Game requests are small (the UpsertUserAll
// requests in the difftest scenarios are 12-17 KB of JSON, and a large real
// one is well under 1 MiB), so these leave a lot of room while keeping one
// request from using more than a few tens of MiB.
var (
	// MaxBody is the largest request body the router accepts.
	MaxBody int64 = 4 << 20
	// MaxInflated is the largest result ReadLimited returns, used for
	// zlib/deflate request bodies.
	MaxInflated int64 = 8 << 20
)

// inflateSlots bounds how many ReadLimited calls run at once, so many
// simultaneous oversized requests cannot each hold MaxInflated bytes. Each
// slot carries a scratch buffer that is reused, so rejecting an oversized
// request allocates nothing once the buffers have grown (at most
// 4 x MaxInflated in total). Callers decompress from memory, which takes
// microseconds for real requests, so waiting for a slot is rare.
var inflateSlots = func() chan []byte {
	c := make(chan []byte, 4)
	for range cap(c) {
		c <- nil
	}
	return c
}()

// ErrTooLarge is returned by ReadLimited when the data exceeds MaxInflated.
var ErrTooLarge = errors.New("decompressed data too large")

// ReadLimited reads r to the end, like io.ReadAll, but gives up with
// ErrTooLarge after MaxInflated bytes. Use it on decompressors so a small
// compressed request cannot expand without bound. r must read from memory
// (a decompressor over a byte slice), not from the network, because at most
// four calls run at a time.
func ReadLimited(r io.Reader) ([]byte, error) {
	buf := <-inflateSlots
	defer func() { inflateSlots <- buf[:0] }()
	buf = buf[:0]
	for {
		if len(buf) == cap(buf) {
			n := max(2*cap(buf), 4096)
			if int64(n) > MaxInflated+1 {
				n = int(MaxInflated + 1)
			}
			grown := make([]byte, len(buf), n)
			copy(grown, buf)
			buf = grown
		}
		n, err := r.Read(buf[len(buf):cap(buf)])
		buf = buf[:len(buf)+n]
		if int64(len(buf)) > MaxInflated {
			return nil, ErrTooLarge
		}
		if err != nil {
			if err == io.EOF {
				err = nil
			}
			// Like io.ReadAll: what was read, plus the error if any.
			out := make([]byte, len(buf))
			copy(out, buf)
			return out, err
		}
	}
}

// LimitBody rejects a request whose declared Content-Length is over MaxBody
// with 413 and reports false; otherwise it caps r.Body at MaxBody, so a
// chunked body that grows past it makes Body fail.
func LimitBody(w http.ResponseWriter, r *http.Request) bool {
	if r.ContentLength > MaxBody {
		Text(w, http.StatusRequestEntityTooLarge, "Request Entity Too Large")
		return false
	}
	if r.Body != nil && r.Body != http.NoBody {
		r.Body = http.MaxBytesReader(w, r.Body, MaxBody)
	}
	return true
}
