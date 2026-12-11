package eaapi

import (
	"fmt"
	"strings"
)

// Attr is one node attribute. Attributes keep their order on the wire.
type Attr struct{ Name, Value string }

// Node is one XML node. Integer types (bools and ip4 included) keep their
// values in Ints, float types in Floats, strings in Str and blobs in Bin.
// A non-array node has Type.Count values; an array node has a multiple of it.
type Node struct {
	Name     string
	Type     *Type
	Array    bool
	Ints     []int64
	Floats   []float64
	Str      string
	Bin      []byte
	Attrs    []Attr
	Children []*Node
}

// V makes a void node with attributes given as name, value pairs.
func V(name string, attrs ...string) *Node {
	n := &Node{Name: name, Type: Void}
	for i := 0; i+1 < len(attrs); i += 2 {
		n.Set(attrs[i], attrs[i+1])
	}
	return n
}

// New makes a typed node. v may be an integer, bool, float, string, []byte,
// or a slice of numbers/bools holding the Type.Count values of a multi-value
// type. A slice for a single-value type makes an array, as eaapi treats lists.
func New(name string, t *Type, v any) *Node {
	n := &Node{Name: name, Type: t}
	n.setValue(v)
	if t.Count == 1 && isSlice(v) {
		n.Array = true
	}
	return n
}

// NewArray makes an array node from a slice of values (for multi-value
// types, Count values per element, flattened).
func NewArray(name string, t *Type, v any) *Node {
	n := &Node{Name: name, Type: t, Array: true}
	n.setValue(v)
	return n
}

func isSlice(v any) bool {
	switch v.(type) {
	case []int, []int64, []int32, []int16, []int8, []uint8, []uint16, []uint32, []uint64, []bool, []float64, []float32:
		_, blob := v.([]byte)
		return !blob
	}
	return false
}

func toInt(v any) (int64, bool) {
	switch x := v.(type) {
	case int:
		return int64(x), true
	case int8:
		return int64(x), true
	case int16:
		return int64(x), true
	case int32:
		return int64(x), true
	case int64:
		return x, true
	case uint:
		return int64(x), true
	case uint8:
		return int64(x), true
	case uint16:
		return int64(x), true
	case uint32:
		return int64(x), true
	case uint64:
		return int64(x), true
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	case float64:
		return int64(x), true
	case float32:
		return int64(x), true
	}
	return 0, false
}

func (n *Node) setValue(v any) {
	t := n.Type
	switch {
	case t == Void:
	case t.Kind == 's':
		switch x := v.(type) {
		case string:
			n.Str = x
		case nil:
		default:
			n.Str = fmt.Sprint(x)
		}
	case t.Kind == 'S':
		if b, ok := v.([]byte); ok {
			n.Bin = b
		} else if s, ok := v.(string); ok {
			n.Bin = []byte(s)
		}
	case t.isFloat():
		n.Floats = nil
		for _, x := range flatten(v) {
			switch f := x.(type) {
			case float64:
				n.Floats = append(n.Floats, f)
			case float32:
				n.Floats = append(n.Floats, float64(f))
			default:
				i, _ := toInt(f)
				n.Floats = append(n.Floats, float64(i))
			}
		}
	case t == IPv4:
		if s, ok := v.(string); ok {
			n.Ints = ParseIP(s)
			return
		}
		if i, ok := v.(int64); ok && !isSlice(v) {
			n.Ints = ipInts(uint32(i))
			return
		}
		if i, ok := v.(int); ok {
			n.Ints = ipInts(uint32(i))
			return
		}
		fallthrough
	default:
		n.Ints = nil
		for _, x := range flatten(v) {
			i, _ := toInt(x)
			n.Ints = append(n.Ints, i)
		}
	}
}

func ipInts(ip uint32) []int64 {
	return []int64{int64(ip >> 24 & 0xff), int64(ip >> 16 & 0xff), int64(ip >> 8 & 0xff), int64(ip & 0xff)}
}

// ParseIP turns "a.b.c.d" into its four octets (zeros on bad input).
func ParseIP(s string) []int64 {
	out := make([]int64, 4)
	for i, p := range strings.SplitN(strings.TrimSpace(s), ".", 4) {
		var x int64
		fmt.Sscan(p, &x)
		out[i] = x & 0xff
	}
	return out
}

func flatten(v any) []any {
	var out []any
	switch x := v.(type) {
	case nil:
	case []int:
		for _, i := range x {
			out = append(out, i)
		}
	case []int64:
		for _, i := range x {
			out = append(out, i)
		}
	case []int32:
		for _, i := range x {
			out = append(out, i)
		}
	case []int16:
		for _, i := range x {
			out = append(out, i)
		}
	case []int8:
		for _, i := range x {
			out = append(out, i)
		}
	case []uint8:
		for _, i := range x {
			out = append(out, i)
		}
	case []uint16:
		for _, i := range x {
			out = append(out, i)
		}
	case []uint32:
		for _, i := range x {
			out = append(out, i)
		}
	case []uint64:
		for _, i := range x {
			out = append(out, i)
		}
	case []bool:
		for _, i := range x {
			out = append(out, i)
		}
	case []float64:
		for _, i := range x {
			out = append(out, i)
		}
	case []float32:
		for _, i := range x {
			out = append(out, i)
		}
	default:
		out = append(out, v)
	}
	return out
}

// Count is the number of elements of an array node (1 for other nodes).
func (n *Node) Count() int {
	if !n.Array {
		return 1
	}
	if n.Type.Kind == 's' || n.Type.Kind == 'S' || n.Type.Count == 0 {
		return 0
	}
	if n.Type.isFloat() {
		return len(n.Floats) / n.Type.Count
	}
	return len(n.Ints) / n.Type.Count
}

// Add appends a typed child and returns it.
func (n *Node) Add(name string, t *Type, v any) *Node {
	c := New(name, t, v)
	n.Children = append(n.Children, c)
	return c
}

// AddVoid appends a void child with attributes and returns it.
func (n *Node) AddVoid(name string, attrs ...string) *Node {
	c := V(name, attrs...)
	n.Children = append(n.Children, c)
	return c
}

// Append appends existing nodes and returns n.
func (n *Node) Append(cs ...*Node) *Node {
	for _, c := range cs {
		if c != nil {
			n.Children = append(n.Children, c)
		}
	}
	return n
}

// Set sets an attribute, keeping its position if it already exists.
func (n *Node) Set(name, value string) *Node {
	for i := range n.Attrs {
		if n.Attrs[i].Name == name {
			n.Attrs[i].Value = value
			return n
		}
	}
	n.Attrs = append(n.Attrs, Attr{name, value})
	return n
}

// Attr returns an attribute's value ("" when missing).
func (n *Node) Attr(name string) string {
	v, _ := n.Lookup(name)
	return v
}

// Lookup returns an attribute's value and whether it exists.
func (n *Node) Lookup(name string) (string, bool) {
	if n == nil {
		return "", false
	}
	for _, a := range n.Attrs {
		if a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

// Child returns the first child with the name, or nil.
func (n *Node) Child(name string) *Node {
	if n == nil {
		return nil
	}
	for _, c := range n.Children {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// All returns every child with the name.
func (n *Node) All(name string) []*Node {
	if n == nil {
		return nil
	}
	var out []*Node
	for _, c := range n.Children {
		if c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

// Path walks children by a "a/b/c" path, returning nil if any is missing.
func (n *Node) Path(path string) *Node {
	cur := n
	for _, p := range strings.Split(path, "/") {
		if p == "" {
			continue
		}
		cur = cur.Child(p)
		if cur == nil {
			return nil
		}
	}
	return cur
}

// Int returns the first integer value (floats truncated, strings parsed).
func (n *Node) Int() int64 {
	if n == nil || n.Type == nil {
		return 0
	}
	switch {
	case len(n.Ints) > 0:
		return n.Ints[0]
	case len(n.Floats) > 0:
		return int64(n.Floats[0])
	case n.Type.Kind == 's':
		var x int64
		fmt.Sscan(strings.TrimSpace(n.Str), &x)
		return x
	}
	return 0
}

// Text returns a string node's value, or the text form of any other value.
func (n *Node) Text() string {
	if n == nil || n.Type == nil {
		return ""
	}
	if n.Type.Kind == 's' {
		return n.Str
	}
	return n.valueString()
}

// ChildInt returns a child's integer value and whether the child exists.
func (n *Node) ChildInt(name string) (int64, bool) {
	c := n.Child(name)
	if c == nil {
		return 0, false
	}
	return c.Int(), true
}

// ChildText returns a child's text and whether the child exists.
func (n *Node) ChildText(name string) (string, bool) {
	c := n.Child(name)
	if c == nil {
		return "", false
	}
	return c.Text(), true
}

// IntList returns all integer values of a node.
func (n *Node) IntList() []int64 {
	if n == nil {
		return nil
	}
	return n.Ints
}
