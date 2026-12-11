package jsonx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"
)

// PyDumps is Python's json.dumps(v) with the default ", " / ": " separators.
// ensureASCII is json.dumps' ensure_ascii (True by default in Python):
// non-ASCII characters are written as \uXXXX escapes (surrogate pairs above
// the BMP). Values without a Python JSON form fall back to Marshal.
func PyDumps(v any, ensureASCII bool) string {
	var b bytes.Buffer
	pyEnc(&b, v, ensureASCII)
	return b.String()
}

func pyEnc(b *bytes.Buffer, v any, ascii bool) {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case *Obj:
		if x == nil {
			b.WriteString("null")
			return
		}
		b.WriteByte('{')
		for i, k := range x.Keys() {
			if i > 0 {
				b.WriteString(", ")
			}
			pyStr(b, k, ascii)
			b.WriteString(": ")
			pyEnc(b, x.Get(k), ascii)
		}
		b.WriteByte('}')
	case map[string]any:
		pyEnc(b, FromMap(x), ascii)
	case []any:
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteString(", ")
			}
			pyEnc(b, e, ascii)
		}
		b.WriteByte(']')
	case string:
		pyStr(b, x, ascii)
	case json.Number:
		b.WriteString(string(x))
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case int:
		b.WriteString(strconv.Itoa(x))
	case int32:
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case float64:
		b.WriteString(PyFloat(x))
	case json.RawMessage:
		if d, err := Decode(x); err == nil {
			pyEnc(b, d, ascii)
			return
		}
		b.Write(x)
	default:
		raw, err := Marshal(x)
		if err != nil {
			raw = []byte(strconv.Quote(fmt.Sprint(x)))
		}
		if d, err := Decode(raw); err == nil {
			pyEnc(b, d, ascii)
			return
		}
		b.Write(raw)
	}
}

const pyHex = "0123456789abcdef"

func pyU(b *bytes.Buffer, r rune) {
	b.WriteString("\\u")
	b.WriteByte(pyHex[r>>12&0xf])
	b.WriteByte(pyHex[r>>8&0xf])
	b.WriteByte(pyHex[r>>4&0xf])
	b.WriteByte(pyHex[r&0xf])
}

// pyStr is py_encode_basestring(_ascii).
func pyStr(b *bytes.Buffer, s string, ascii bool) {
	b.WriteByte('"')
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			switch c {
			case '"':
				b.WriteString("\\\"")
			case '\\':
				b.WriteString("\\\\")
			case '\n':
				b.WriteString("\\n")
			case '\r':
				b.WriteString("\\r")
			case '\t':
				b.WriteString("\\t")
			case '\b':
				b.WriteString("\\b")
			case '\f':
				b.WriteString("\\f")
			default:
				if c < 0x20 || (ascii && c == 0x7f) {
					pyU(b, rune(c))
				} else {
					b.WriteByte(c)
				}
			}
			i++
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		if ascii {
			if r > 0xffff {
				r1, r2 := utf16.EncodeRune(r)
				pyU(b, r1)
				pyU(b, r2)
			} else {
				pyU(b, r)
			}
		} else {
			b.WriteString(s[i : i+n])
		}
		i += n
	}
	b.WriteByte('"')
}
