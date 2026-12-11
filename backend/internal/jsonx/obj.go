// Package jsonx holds the dynamic JSON values the ported handlers work with.
//
// The Python server passes dicts around: request bodies, database rows and
// responses. Obj is the Go stand-in: an insertion-ordered map, so responses
// keep the field order the Python code produced and rows keep column order.
package jsonx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"time"
)

// Obj is an insertion-ordered string-keyed map, the equivalent of a Python dict.
type Obj struct {
	keys []string
	m    map[string]any
}

// New returns an empty Obj.
func New() *Obj { return &Obj{m: map[string]any{}} }

// O builds an Obj from alternating key, value arguments: O("a", 1, "b", "x").
func O(kv ...any) *Obj {
	if len(kv)%2 != 0 {
		panic("jsonx.O: odd number of arguments")
	}
	o := &Obj{keys: make([]string, 0, len(kv)/2), m: make(map[string]any, len(kv)/2)}
	for i := 0; i < len(kv); i += 2 {
		k, ok := kv[i].(string)
		if !ok {
			panic(fmt.Sprintf("jsonx.O: key %v is not a string", kv[i]))
		}
		o.Set(k, kv[i+1])
	}
	return o
}

// FromMap copies a Go map into an Obj with keys sorted.
func FromMap(m map[string]any) *Obj {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	o := New()
	for _, k := range ks {
		o.Set(k, m[k])
	}
	return o
}

func (o *Obj) init() {
	if o.m == nil {
		o.m = map[string]any{}
	}
}

// Set assigns a key, keeping its original position if it already exists.
func (o *Obj) Set(k string, v any) *Obj {
	o.init()
	if _, ok := o.m[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.m[k] = v
	return o
}

// Get returns the value for k, or nil.
func (o *Obj) Get(k string) any {
	if o == nil || o.m == nil {
		return nil
	}
	return o.m[k]
}

// Lookup returns the value and whether the key exists.
func (o *Obj) Lookup(k string) (any, bool) {
	if o == nil || o.m == nil {
		return nil, false
	}
	v, ok := o.m[k]
	return v, ok
}

// Has reports whether k exists (Python: k in d).
func (o *Obj) Has(k string) bool {
	_, ok := o.Lookup(k)
	return ok
}

// Del removes k and returns its old value (Python: d.pop(k, None)).
func (o *Obj) Del(k string) any {
	if o == nil || o.m == nil {
		return nil
	}
	v, ok := o.m[k]
	if !ok {
		return nil
	}
	delete(o.m, k)
	for i, kk := range o.keys {
		if kk == k {
			o.keys = append(o.keys[:i:i], o.keys[i+1:]...)
			break
		}
	}
	return v
}

// Keys returns the keys in insertion order.
func (o *Obj) Keys() []string {
	if o == nil {
		return nil
	}
	return append([]string(nil), o.keys...)
}

// Len returns the number of keys.
func (o *Obj) Len() int {
	if o == nil {
		return 0
	}
	return len(o.keys)
}

// Range calls fn for each key in order; stop by returning false.
func (o *Obj) Range(fn func(k string, v any) bool) {
	if o == nil {
		return
	}
	for _, k := range o.Keys() {
		if !fn(k, o.m[k]) {
			return
		}
	}
}

// Clone returns a shallow copy (Python: dict(d) / d.copy()).
func (o *Obj) Clone() *Obj {
	n := New()
	if o == nil {
		return n
	}
	for _, k := range o.keys {
		n.Set(k, o.m[k])
	}
	return n
}

// Update copies every key of other into o (Python: d.update(other)).
func (o *Obj) Update(other *Obj) *Obj {
	other.Range(func(k string, v any) bool { o.Set(k, v); return true })
	return o
}

// Map returns a plain Go map copy.
func (o *Obj) Map() map[string]any {
	m := make(map[string]any, o.Len())
	o.Range(func(k string, v any) bool { m[k] = v; return true })
	return m
}

// Typed accessors. They convert the way Python's int()/str()/bool() would and
// return the zero value when the key is missing.

func (o *Obj) Int(k string) int64     { return ToInt(o.Get(k)) }
func (o *Obj) Int32(k string) int     { return int(ToInt(o.Get(k))) }
func (o *Obj) Float(k string) float64 { return ToFloat(o.Get(k)) }
func (o *Obj) Str(k string) string    { return ToStr(o.Get(k)) }
func (o *Obj) Bool(k string) bool     { return Truthy(o.Get(k)) }
func (o *Obj) Obj(k string) *Obj      { return AsObj(o.Get(k)) }
func (o *Obj) List(k string) []any    { return AsList(o.Get(k)) }
func (o *Obj) Time(k string) time.Time {
	t, _ := o.Get(k).(time.Time)
	return t
}

// IsNil reports whether the key is missing or holds nil (Python: d.get(k) is None).
func (o *Obj) IsNil(k string) bool { return o.Get(k) == nil }

// Objs returns the list under k as []*Obj, skipping non-object items.
func (o *Obj) Objs(k string) []*Obj { return AsObjs(o.Get(k)) }

// MarshalJSON encodes in key order, Python json.dumps style (no HTML escaping).
func (o *Obj) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	if err := encode(&b, o); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// UnmarshalJSON decodes keeping key order; numbers become json.Number.
func (o *Obj) UnmarshalJSON(data []byte) error {
	v, err := Decode(data)
	if err != nil {
		return err
	}
	src, ok := v.(*Obj)
	if !ok {
		return fmt.Errorf("jsonx: expected object, got %T", v)
	}
	*o = *src
	return nil
}

// Marshal encodes any value the handlers produce.
func Marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	if err := encode(&b, v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// MustMarshal is Marshal that panics on error.
func MustMarshal(v any) []byte {
	b, err := Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

// Dumps returns json.dumps(v) as a string.
func Dumps(v any) string { return string(MustMarshal(v)) }

func encode(b *bytes.Buffer, v any) error {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case *Obj:
		if x == nil {
			b.WriteString("null")
			return nil
		}
		b.WriteByte('{')
		for i, k := range x.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			encodeString(b, k)
			b.WriteByte(':')
			if err := encode(b, x.m[k]); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	case map[string]any:
		return encode(b, FromMap(x))
	case []any:
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := encode(b, e); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	case []*Obj:
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := encode(b, e); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	case string:
		encodeString(b, x)
	case json.Number:
		b.WriteString(string(x))
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case int:
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case int8:
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case int16:
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case int32:
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case uint:
		b.WriteString(strconv.FormatUint(uint64(x), 10))
	case uint8:
		b.WriteString(strconv.FormatUint(uint64(x), 10))
	case uint16:
		b.WriteString(strconv.FormatUint(uint64(x), 10))
	case uint32:
		b.WriteString(strconv.FormatUint(uint64(x), 10))
	case uint64:
		b.WriteString(strconv.FormatUint(x, 10))
	case float32:
		b.WriteString(PyFloat(float64(x)))
	case float64:
		b.WriteString(PyFloat(x))
	case time.Time:
		encodeString(b, PyTimeStr(x))
	case json.RawMessage:
		b.Write(x)
	default:
		raw, err := json.Marshal(x)
		if err != nil {
			return err
		}
		b.Write(raw)
	}
	return nil
}

func encodeString(b *bytes.Buffer, s string) {
	var tmp bytes.Buffer
	enc := json.NewEncoder(&tmp)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	b.Write(bytes.TrimRight(tmp.Bytes(), "\n"))
}

// PyFloat formats a float like Python's repr (1.0 stays "1.0").
func PyFloat(f float64) string {
	if math.IsInf(f, 1) {
		return "Infinity"
	}
	if math.IsInf(f, -1) {
		return "-Infinity"
	}
	if math.IsNaN(f) {
		return "NaN"
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e16 {
		return strconv.FormatFloat(f, 'f', 1, 64)
	}
	s := strconv.FormatFloat(f, 'g', -1, 64)
	return s
}

// Decode parses JSON keeping object key order. Objects become *Obj, arrays
// []any, numbers json.Number (like Python ints/floats they keep their text).
func Decode(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := decodeValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("jsonx: trailing data")
		}
		return nil, err
	}
	return v, nil
}

// DecodeObj parses a JSON object.
func DecodeObj(data []byte) (*Obj, error) {
	v, err := Decode(data)
	if err != nil {
		return nil, err
	}
	o, ok := v.(*Obj)
	if !ok {
		return nil, fmt.Errorf("jsonx: expected JSON object, got %T", v)
	}
	return o, nil
}

func decodeValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			o := New()
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k, ok := kt.(string)
				if !ok {
					return nil, fmt.Errorf("jsonx: bad object key %v", kt)
				}
				v, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				o.Set(k, v)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return o, nil
		case '[':
			arr := []any{}
			for dec.More() {
				v, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, v)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return arr, nil
		}
		return nil, fmt.Errorf("jsonx: unexpected delimiter %v", t)
	default:
		return tok, nil
	}
}
