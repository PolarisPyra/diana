package unity

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

// readError is the panic value used by binReader when data runs out or is
// invalid. Package entry points recover it and return it as an error.
type readError struct{ msg string }

func (e readError) Error() string { return e.msg }

func fail(format string, args ...any) {
	panic(readError{fmt.Sprintf(format, args...)})
}

// catch turns a readError panic into *err; other panics propagate.
func catch(err *error) {
	if r := recover(); r != nil {
		if re, ok := r.(readError); ok {
			*err = re
			return
		}
		panic(r)
	}
}

// binReader is UnityPy's EndianBinaryReader over a byte slice. Alignment is
// relative to the start of the slice.
type binReader struct {
	b   []byte
	pos int
	be  bool
}

func newReader(b []byte, bigEndian bool) *binReader { return &binReader{b: b, be: bigEndian} }

func (r *binReader) order() binary.ByteOrder {
	if r.be {
		return binary.BigEndian
	}
	return binary.LittleEndian
}

func (r *binReader) take(n int) []byte {
	if n < 0 || r.pos < 0 || r.pos+n > len(r.b) {
		fail("read of %d bytes at %d past the end (%d)", n, r.pos, len(r.b))
	}
	s := r.b[r.pos : r.pos+n]
	r.pos += n
	return s
}

func (r *binReader) u8() uint8     { return r.take(1)[0] }
func (r *binReader) i8() int8      { return int8(r.take(1)[0]) }
func (r *binReader) boolean() bool { return r.take(1)[0] != 0 }
func (r *binReader) u16() uint16   { return r.order().Uint16(r.take(2)) }
func (r *binReader) i16() int16    { return int16(r.u16()) }
func (r *binReader) u32() uint32   { return r.order().Uint32(r.take(4)) }
func (r *binReader) i32() int32    { return int32(r.u32()) }
func (r *binReader) u64() uint64   { return r.order().Uint64(r.take(8)) }
func (r *binReader) i64() int64    { return int64(r.u64()) }
func (r *binReader) f32() float32  { return math.Float32frombits(r.u32()) }
func (r *binReader) f64() float64  { return math.Float64frombits(r.u64()) }

func (r *binReader) bytes(n int) []byte { return bytes.Clone(r.take(n)) }

// cstring reads a NUL-terminated string (read_string_to_null).
func (r *binReader) cstring() string {
	if r.pos > len(r.b) {
		fail("string past the end")
	}
	i := bytes.IndexByte(r.b[r.pos:], 0)
	if i < 0 {
		fail("unterminated string at %d", r.pos)
	}
	s := string(r.b[r.pos : r.pos+i])
	r.pos += i + 1
	return s
}

// cstringMax reads at most max bytes, stopping at a NUL.
func (r *binReader) cstringMax(max int) []byte {
	end := r.pos + max
	if end > len(r.b) {
		end = len(r.b)
	}
	s := r.b[r.pos:end]
	if i := bytes.IndexByte(s, 0); i >= 0 {
		r.pos += i + 1
		return s[:i]
	}
	r.pos = end
	return s
}

func (r *binReader) align(n int) {
	if m := r.pos % n; m != 0 {
		r.pos += n - m
	}
}

func (r *binReader) alignedString() string {
	n := int(r.i32())
	s := string(r.take(n))
	r.align(4)
	return s
}
